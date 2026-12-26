package postCounter

import (
	"database/sql"
	"dle-static-generator/config"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

type PostCounter struct {
	db         *sql.DB
	config     *config.SiteConfig
	isInitMain bool
	Main       int
	Categories map[int]int
}

func New(db *sql.DB, config *config.SiteConfig) (*PostCounter, error) {
	postCounter := PostCounter{
		db:     db,
		config: config,
	}

	main, err := postCounter.getCountAllMain()
	if err != nil {
		return nil, err
	}
	postCounter.Main = main

	categories, err := postCounter.getCountAllCategories()
	if err != nil {
		return nil, err
	}
	postCounter.Main = main
	postCounter.Categories = categories

	return &postCounter, nil
}

func (p *PostCounter) getCountAllMain() (int, error) {
	var count int
	query := "SELECT count(*) FROM dle_post where autor = 'Admin' and approve = 1"
	err := p.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count posts: %w", err)
	}

	return count, nil
}
func (p *PostCounter) GetCategoryIds() ([]int, error) {
	var ids []int

	query := "SELECT id FROM dle_category"
	categories, err := p.db.Query(query)

	if err != nil {
		return nil, fmt.Errorf("select categories: %w", err)
	}
	defer categories.Close()

	for categories.Next() {
		var id int

		if err := categories.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan post: %w", err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}
func (p *PostCounter) GetCategoryNames() (map[int]string, error) {
	names := make(map[int]string)

	query := "SELECT id, alt_name FROM dle_category"
	categories, err := p.db.Query(query)

	if err != nil {
		return nil, fmt.Errorf("select category names: %w", err)
	}
	defer categories.Close()

	for categories.Next() {
		var categoryId int
		var categoryName string

		if err := categories.Scan(&categoryId, &categoryName); err != nil {
			return nil, fmt.Errorf("scan categories: %w", err)
		}
		names[categoryId] = categoryName
	}

	return names, nil
}
func (p *PostCounter) getCountAllCategories() (map[int]int, error) {
	counts := make(map[int]int)
	categories, err := p.GetCategoryIds()
	if err != nil {
		return nil, fmt.Errorf("get categories: %w", err)
	}
	for _, id := range categories {
		query := `
			SELECT COUNT(*)
			FROM dle_post
			WHERE autor = 'Admin'
			  AND approve = 1
			  AND category REGEXP CONCAT('(^|,)', ?, '(,|$)')
		`
		var count int
		err := p.db.QueryRow(query, id).Scan(&count)
		if err != nil {
			return nil, fmt.Errorf("scan post: %w", err)
		}
		counts[id] = count
	}
	return counts, nil
}

func (s *PostCounter) GetExistsPostFiles() (map[int]struct{}, error) {
	results := make(map[int]struct{})
	postFolderPath := s.config.GetOriginalPostPagesFolder()
	files, err := os.ReadDir(postFolderPath)
	if err != nil {
		return nil, fmt.Errorf("read post folder: %w", err)
	}
	re := regexp.MustCompile(`^post_page_(\d+)_.+\.html$`)
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		matches := re.FindStringSubmatch(file.Name())
		if len(matches) != 2 {
			continue
		}
		id, err := strconv.Atoi(matches[1])
		if err != nil {
			continue
		}

		results[id] = struct{}{}
	}
	return results, nil
}

//func (p *PostCounter) String() string {
//	return fmt.Sprintf(
//		"PostCounter\nMain: %d\nCategories: %v\n",
//		p.Main,
//		p.Categories,
//	)
//}
