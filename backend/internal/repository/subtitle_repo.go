package repository

import (
	"context"
	"database/sql"
	"log"

	"github.com/Jacke/downsub/models"
	"github.com/jmoiron/sqlx"
)

type SubtitleRepository struct {
	db *sqlx.DB
}

func NewSubtitleRepository(db *sqlx.DB) *SubtitleRepository {
	return &SubtitleRepository{db: db}
}

func (r *SubtitleRepository) SaveSubtitle(ctx context.Context, s *models.Subtitle) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO subtitles (video_id, title, added_at, author, author_url, url, thumbnail)
		VALUES (:video_id, :title, :added_at, :author, :author_url, :url, :thumbnail)
		ON CONFLICT(video_id) DO UPDATE SET
			title=excluded.title,
			added_at=excluded.added_at,
			author=excluded.author,
			author_url=excluded.author_url,
			url=excluded.url,
			thumbnail=excluded.thumbnail;
	`, s)
	return err
}

func (r *SubtitleRepository) GetSubtitle(ctx context.Context, videoID string) (*models.Subtitle, error) {
	var subtitle models.Subtitle
	err := r.db.GetContext(ctx, &subtitle, `SELECT * FROM subtitles WHERE video_id = ?`, videoID)
	if err != nil {
		return nil, err
	}
	return &subtitle, nil
}

func (r *SubtitleRepository) GetAllSubtitles(ctx context.Context) ([]models.Subtitle, error) {
	var subtitles []models.Subtitle
	err := r.db.SelectContext(ctx, &subtitles, `SELECT * FROM subtitles ORDER BY added_at DESC`)
	if err != nil {
		log.Printf("❌ %s", err)
		return nil, err
	}
	return subtitles, nil
}

func (r *SubtitleRepository) DeleteSubtitle(ctx context.Context, videoID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM subtitles WHERE video_id = ?`, videoID)
	return err
}

func (r *SubtitleRepository) UpdateSubtitleFields(ctx context.Context, videoID string, title string, author string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE subtitles
		SET title = ?, author = ?
		WHERE video_id = ?
	`, title, author, videoID)
	return err
}

type NullString = sql.NullString

func NewNullString(s string) NullString {
	return NullString{
		String: s,
		Valid:  s != "",
	}
}
