// Package downsub provides a client for the DownSub API to fetch and download
// YouTube subtitle files.
package downsub

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	apperrors "github.com/Jacke/downsum/internal/errors"
)

const (
	defaultKey          = "zthxw34cdp6wfyxmpad38v52t3hsz6c5"
	downsubEndpoint     = "https://get.downsub.com"
	downloadSubtitleURL = "https://download.subtitle.to/"
)

var (
	// ErrEmptyURL is returned when video URL parameter is empty.
	ErrEmptyURL = errors.New("downsub: empty video url")
	// ErrNoSubtitleToken is returned when API response has no subtitle link/token.
	ErrNoSubtitleToken = errors.New("downsub: subtitle token not found in response")
)

// Result contains data required to download subtitles.
type Result struct {
	Title       string
	Token       string
	Status      string
	DownloadSRT string
	DownloadTXT string
}

type cryptoJSPayload struct {
	Ct string `json:"ct"`
	IV string `json:"iv"`
	S  string `json:"s"`
}

type downsubSubtitle struct {
	URL string `json:"url"`
}

type downsubResponse struct {
	State              int               `json:"state"`
	Message            string            `json:"message"`
	Title              string            `json:"title"`
	Subtitles          []downsubSubtitle `json:"subtitles"`
	SubtitlesAutoTrans []downsubSubtitle `json:"subtitlesAutoTrans"`
}

// Fetch retrieves subtitle metadata for YouTube video URL using DownSub API.
func Fetch(ctx context.Context, videoURL string) (*Result, error) {
	if strings.TrimSpace(videoURL) == "" {
		return nil, ErrEmptyURL
	}

	token, err := encryptPostToken(videoURL)
	if err != nil {
		return nil, fmt.Errorf("downsub: encrypt post token: %w", err)
	}

	payload := map[string]string{
		"url":  videoURL,
		"data": token,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("downsub: marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, downsubEndpoint, bytes.NewReader(jsonPayload))
	if err != nil {
		return nil, fmt.Errorf("downsub: create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// No client-level timeout — rely on the context deadline passed by the caller.
	// For ASR (auto-generated) captions, downsub.com can take 60–90s to respond.
	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		// Wrap network errors with YouTubeError for proper classification
		return nil, apperrors.NewYouTubeError(apperrors.YouTubeErrorNetworkError, fmt.Sprintf("downsub: request failed: %v", err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("downsub: read response: %w", err)
	}

	log.Printf("[downsub] videoURL=%s http_status=%d raw_response=%s", videoURL, resp.StatusCode, string(body))

	var parsed downsubResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("downsub: parse response: %w", err)
	}

	result := &Result{
		Title: parsed.Title,
	}

	if parsed.State == 0 {
		msg := parsed.Message
		if msg == "" {
			msg = "unknown error"
		}

		result.Status = "error"

		// Parse YouTube-specific error from message
		ytErr := apperrors.ParseYouTubeError(msg)

		return result, ytErr
	}

	// Prefer manual subtitles; fall back to auto-generated/auto-translated.
	var subtitleToken string

	switch {
	case len(parsed.Subtitles) > 0 && parsed.Subtitles[0].URL != "":
		subtitleToken = parsed.Subtitles[0].URL
	case len(parsed.SubtitlesAutoTrans) > 0 && parsed.SubtitlesAutoTrans[0].URL != "":
		subtitleToken = parsed.SubtitlesAutoTrans[0].URL
	default:
		result.Status = "404"
		return result, apperrors.NewYouTubeError(apperrors.YouTubeErrorNoCaptions, "no subtitle token in response")
	}

	result.Status = "200"
	result.Token = subtitleToken

	encodedTitle := url.QueryEscape(result.Title)
	result.DownloadSRT = fmt.Sprintf("%s?title=%s&url=%s&type=srt", downloadSubtitleURL, encodedTitle, subtitleToken)
	result.DownloadTXT = fmt.Sprintf("%s?title=%s&url=%s&type=txt", downloadSubtitleURL, encodedTitle, subtitleToken)

	return result, nil
}

// Download requests subtitles based on provided result token and returns the content bytes.
func Download(ctx context.Context, res *Result, format string) ([]byte, error) {
	if res == nil {
		return nil, errors.New("downsub: result is nil")
	}

	if res.Token == "" {
		return nil, ErrNoSubtitleToken
	}

	if format != "txt" && format != "srt" {
		return nil, fmt.Errorf("downsub: unsupported format %q", format)
	}

	encodedTitle := strings.ReplaceAll(url.QueryEscape(res.Title), "+", "%20")
	downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s", downloadSubtitleURL, encodedTitle, res.Token, format)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return nil, fmt.Errorf("downsub: create download request: %w", err)
	}

	client := &http.Client{Timeout: 90 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("downsub: download request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downsub: download http %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("downsub: read download body: %w", err)
	}

	return body, nil
}

func encryptPostToken(videoURL string) (string, error) {
	quotedURLBytes, err := json.Marshal(videoURL)
	if err != nil {
		return "", err
	}

	innerPayload, err := encryptCryptojsToken(string(quotedURLBytes), defaultKey)
	if err != nil {
		return "", err
	}

	innerJSON, err := json.Marshal(innerPayload)
	if err != nil {
		return "", err
	}

	innerB64 := base64.StdEncoding.EncodeToString(innerJSON)
	innerQuoted := fmt.Sprintf("\"%s\"", innerB64)

	outerPayload, err := encryptCryptojsToken(innerQuoted, videoURL)
	if err != nil {
		return "", err
	}

	outerJSON, err := json.Marshal(outerPayload)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(outerJSON), nil
}

func encryptCryptojsToken(plaintext, password string) (*cryptoJSPayload, error) {
	salt := make([]byte, 8)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("generate salt: %w", err)
	}

	key, iv := evpKDF([]byte(password), salt, 32, 16)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	padded := pkcs7Pad([]byte(plaintext), aes.BlockSize)
	ciphertext := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, padded)

	return &cryptoJSPayload{
		Ct: base64.StdEncoding.EncodeToString(ciphertext),
		IV: hex.EncodeToString(iv),
		S:  hex.EncodeToString(salt),
	}, nil
}

func evpKDF(password, salt []byte, keyLen, ivLen int) ([]byte, []byte) {
	required := keyLen + ivLen
	data := make([]byte, 0, required)

	var prev []byte

	for len(data) < required {
		hash := md5.New()
		hash.Write(prev)
		hash.Write(password)
		hash.Write(salt)
		prev = hash.Sum(nil)
		data = append(data, prev...)
	}

	key := make([]byte, keyLen)
	iv := make([]byte, ivLen)

	copy(key, data[:keyLen])
	copy(iv, data[keyLen:required])

	return key, iv
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)

	return append(data, padtext...)
}
