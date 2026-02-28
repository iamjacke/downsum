package grpcserver

import (
	context "context"
	fmt "fmt"
	regexp "regexp"
	strings "strings"
	time "time"

	downsubv1 "github.com/Jacke/downsum/internal/grpcserver/pb/downsubv1"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/version"
	"github.com/Jacke/downsum/pkg/utils"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var languagePattern = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z]{2})?$`)

// Server implements downsub.v1.DownsubService.
type Server struct {
	downsubv1.UnimplementedDownsubServiceServer

	summarySvc  *service.SummaryService
	subtitleSvc *service.SubtitleService
	contentSvc  *service.SubtitleContentService
	storage     storage.Storage
	logger      *zap.Logger
	startTime   time.Time
	grpcPort    int
	environment string
}

// NewServer builds a gRPC server handler with required dependencies.
func NewServer(
	summarySvc *service.SummaryService,
	subtitleSvc *service.SubtitleService,
	contentSvc *service.SubtitleContentService,
	storage storage.Storage,
	logger *zap.Logger,
	grpcPort int,
	environment string,
) *Server {
	return &Server{
		summarySvc:  summarySvc,
		subtitleSvc: subtitleSvc,
		contentSvc:  contentSvc,
		storage:     storage,
		logger:      logger,
		startTime:   time.Now(),
		grpcPort:    grpcPort,
		environment: environment,
	}
}

// CheckHealth returns a lightweight service status response.
func (s *Server) CheckHealth(_ context.Context, _ *downsubv1.HealthRequest) (*downsubv1.HealthResponse, error) {
	return &downsubv1.HealthResponse{
		Status:  "ok",
		Version: version.Detail(),
		Message: fmt.Sprintf("ready env=%s grpc=0.0.0.0:%d", s.environment, s.grpcPort),
		Uptime:  time.Since(s.startTime).Round(time.Second).String(),
	}, nil
}

// GetSubtitles fetches subtitles for a media URL.
func (s *Server) GetSubtitles(ctx context.Context, req *downsubv1.SubtitlesRequest) (*downsubv1.SubtitlesResponse, error) {
	if req == nil || req.Media == nil || strings.TrimSpace(req.Media.Url) == "" {
		return nil, status.Error(codes.InvalidArgument, "media.url is required")
	}

	if _, err := normalizeLanguage(req.Language); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	format, err := normalizeFormat(req.Format)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	videoID, err := utils.ExtractVideoID(req.Media.Url)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid media.url")
	}

	rawBytes, err := s.contentSvc.DownloadAndSaveSubtitle(ctx, videoID, format)
	if err != nil {
		s.logger.Warn("subtitle download failed", zap.String("video_id", videoID), zap.Error(err))
		return nil, status.Error(codes.Unavailable, "failed to download subtitles")
	}

	raw := string(rawBytes)
	segments := parseSegments(raw, format)

	return &downsubv1.SubtitlesResponse{
		RawSubtitles: raw,
		Format:       format,
		Segments:     segments,
	}, nil
}

// GetSummary generates a summary for media subtitles.
func (s *Server) GetSummary(ctx context.Context, req *downsubv1.SummaryRequest) (*downsubv1.SummaryResponse, error) {
	if req == nil || req.Media == nil || strings.TrimSpace(req.Media.Url) == "" {
		return nil, status.Error(codes.InvalidArgument, "media.url is required")
	}

	language, err := normalizeLanguage(req.Language)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	videoID, err := utils.ExtractVideoID(req.Media.Url)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid media.url")
	}

	if err := s.ensureSubtitleMetadata(ctx, videoID); err != nil {
		s.logger.Warn("metadata fetch failed", zap.String("video_id", videoID), zap.Error(err))
		return nil, status.Error(codes.Unavailable, "failed to fetch metadata")
	}

	if _, err := s.contentSvc.DownloadAndSaveSubtitle(ctx, videoID, "txt"); err != nil {
		s.logger.Warn("subtitle text download failed", zap.String("video_id", videoID), zap.Error(err))
		return nil, status.Error(codes.Unavailable, "failed to download subtitle text")
	}

	subtitle, err := s.subtitleSvc.GetSubtitle(ctx, videoID)
	if err != nil {
		s.logger.Error("subtitle not found after metadata fetch", zap.String("video_id", videoID), zap.Error(err))
		return nil, status.Error(codes.Internal, "subtitle record not found")
	}

	summary, err := s.summarySvc.GenerateSummaryWithTemplate(ctx, subtitle.ID, 1, language, "", "")
	if err != nil {
		s.logger.Error("summary generation failed", zap.Int64("subtitle_id", subtitle.ID), zap.Error(err))
		return nil, status.Error(codes.Internal, "summary generation failed")
	}

	if summary.StoragePath == "" {
		return nil, status.Error(codes.Internal, "summary storage path missing")
	}

	summaryBytes, err := s.storage.Get(ctx, summary.StoragePath)
	if err != nil {
		s.logger.Error("summary storage read failed", zap.String("path", summary.StoragePath), zap.Error(err))
		return nil, status.Error(codes.Internal, "summary content unavailable")
	}

	summaryText := strings.TrimSpace(string(summaryBytes))
	if summaryText == "" {
		return nil, status.Error(codes.Internal, "summary content empty")
	}

	if req.MaxLengthTokens > 0 {
		summaryText = truncateByTokens(summaryText, int(req.MaxLengthTokens))
	}

	highlights := buildHighlights(summaryText, 5) //nolint:mnd
	sections := []*downsubv1.SummarySection{
		{
			Title: summarySectionTitle(language),
			Text:  summaryText,
		},
	}

	return &downsubv1.SummaryResponse{
		Summary:    summaryText,
		Highlights: highlights,
		Sections:   sections,
	}, nil
}

func (s *Server) ensureSubtitleMetadata(ctx context.Context, videoID string) error {
	if s.subtitleSvc.HasSubtitles(ctx, videoID) {
		return nil
	}

	_, err := s.subtitleSvc.FetchAndSaveMetadata(ctx, videoID)
	if err != nil {
		return err
	}

	return nil
}

func normalizeLanguage(language string) (string, error) {
	lang := strings.TrimSpace(language)
	if lang == "" {
		return "en", nil
	}

	if !languagePattern.MatchString(lang) {
		return "", fmt.Errorf("invalid language: %s", lang)
	}

	return strings.ToLower(lang), nil
}

func normalizeFormat(format string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(format))
	if value == "" {
		return "srt", nil
	}

	switch value {
	case "srt", "vtt", "txt":
		return value, nil
	default:
		return "", fmt.Errorf("unsupported format: %s", value)
	}
}

func truncateByTokens(text string, maxTokens int) string {
	if maxTokens <= 0 {
		return text
	}

	parts := strings.Fields(text)
	if len(parts) <= maxTokens {
		return text
	}

	return strings.Join(parts[:maxTokens], " ")
}

func buildHighlights(text string, maxCount int) []string {
	var highlights []string

	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		highlights = append(highlights, line)
		if len(highlights) >= maxCount {
			return highlights
		}
	}

	if len(highlights) == 0 {
		for _, sentence := range splitSentences(text) {
			sentence = strings.TrimSpace(sentence)
			if sentence == "" {
				continue
			}

			highlights = append(highlights, sentence)
			if len(highlights) >= maxCount {
				break
			}
		}
	}

	return highlights
}

func splitSentences(text string) []string {
	var sentences []string

	buffer := strings.Builder{}

	for _, r := range text {
		buffer.WriteRune(r)

		switch r {
		case '.', '!', '?':
			sentences = append(sentences, buffer.String())
			buffer.Reset()
		}
	}

	if buffer.Len() > 0 {
		sentences = append(sentences, buffer.String())
	}

	return sentences
}

func summarySectionTitle(language string) string {
	switch {
	case strings.HasPrefix(language, "ru"):
		return "Summary"
	case strings.HasPrefix(language, "es"):
		return "Resumen"
	case strings.HasPrefix(language, "de"):
		return "Zusammenfassung"
	default:
		return "Summary"
	}
}

func parseSegments(raw string, format string) []*downsubv1.SubtitleSegment {
	switch format {
	case "srt":
		return parseSRT(raw)
	case "vtt":
		return parseVTT(raw)
	case "txt":
		return parsePlainText(raw)
	default:
		return nil
	}
}
