package scanner

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

type Scanner struct {
	db *sql.DB
}

type Post struct {
	ID          int
	Approve     int
	Autor       string
	Category    string
	AltName     string
	AllowMain   int
	RelatedJSON sql.NullString
	Fixed       int
}

func New(db *sql.DB) *Scanner {
	return &Scanner{
		db: db,
	}
}

func (s *Scanner) Scan() error {
	started := time.Now()

	query := `
		SELECT
			id,
			approve,
			autor,
			category,
			alt_name,
			allow_main,
			related_json,
			fixed
		FROM dle_post FORCE INDEX (idx_fixed_date)
		ORDER BY fixed DESC, date DESC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return fmt.Errorf("select posts: %w", err)
	}
	defer rows.Close()

	queryDuration := time.Since(started)

	var (
		count        int64
		firstRowTime time.Duration
	)

	for rows.Next() {
		if count == 0 {
			firstRowTime = time.Since(started)
		}

		var post Post

		if err := rows.Scan(
			&post.ID,
			&post.Approve,
			&post.Autor,
			&post.Category,
			&post.AltName,
			&post.AllowMain,
			&post.RelatedJSON,
			&post.Fixed,
		); err != nil {
			return fmt.Errorf("scan post: %w", err)
		}

		count++

		// Здесь будет обработка записи.
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate posts: %w", err)
	}

	if err := rows.Close(); err != nil {
		return fmt.Errorf("close rows: %w", err)
	}

	totalDuration := time.Since(started)

	var speed float64
	if totalDuration > 0 {
		speed = float64(count) / totalDuration.Seconds()
	}

	log.Printf("========== SCAN BENCHMARK ==========")
	log.Printf("Total records:    %d", count)
	log.Printf("Query duration:   %s", queryDuration)
	log.Printf("First row:        %s", firstRowTime)
	log.Printf("Total duration:   %s", totalDuration)
	log.Printf("Records per sec:  %.2f", speed)
	log.Printf("====================================")

	return nil
}
