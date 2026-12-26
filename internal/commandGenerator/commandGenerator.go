package commandGenerator

import (
	"database/sql"
	"dle-static-generator/config"
	"dle-static-generator/internal/postCounter"
	"dle-static-generator/models"
	"dle-static-generator/utils"
	"errors"
	"fmt"
	"log"
	"os"
	"time"
)

const newsPerPage = 10

type CommandGenerator struct {
	db          *sql.DB
	config      *config.SiteConfig
	postCounter *postCounter.PostCounter

	isFullRebuild bool

	existsPostFiles map[int]struct{}

	postMainIds []int

	postCategoriesIds   map[int][]int
	postCategoriesPages map[int]int

	categoryNames map[int]string

	postMainPage     int
	commandsMain     int
	commandsPost     int
	deletedPostFiles int

	// counts
	countMain     int
	countCategory int

	Commands      []string
	PostProcessed int
}

func New(db *sql.DB, config *config.SiteConfig, postCounter *postCounter.PostCounter, isFullRebuild bool) (*CommandGenerator, error) {

	generator := CommandGenerator{
		db:            db,
		config:        config,
		postCounter:   postCounter,
		postMainPage:  1,
		isFullRebuild: isFullRebuild,
		//postCategoriesIds: postCategoriesIds,
		// counts
		//countMain
	}

	postCategoriesIds, err := generator.getPostCategoriesIds()
	if err != nil {
		return nil, fmt.Errorf("error getting postCategoriesIds: %w", err)
	}
	generator.postCategoriesIds = postCategoriesIds

	postCategoriesPages, err := generator.getPostCategoriesPages()
	if err != nil {
		return nil, fmt.Errorf("error getting postCategoriesPages: %w", err)
	}
	generator.postCategoriesPages = postCategoriesPages

	categoryNames, err := postCounter.GetCategoryNames()
	if err != nil {
		return nil, fmt.Errorf("error getting GetCategoryNames: %w", err)
	}
	generator.categoryNames = categoryNames

	existsPostFiles, err := postCounter.GetExistsPostFiles()
	if err != nil {
		return nil, fmt.Errorf("error getting GetExistsPostFiles: %w", err)
	}
	generator.existsPostFiles = existsPostFiles

	return &generator, nil
}

func (s *CommandGenerator) getPostCategoriesIds() (map[int][]int, error) {
	result := make(map[int][]int)
	categoriesIds, err := s.postCounter.GetCategoryIds()
	if err != nil {
		return nil, fmt.Errorf("error getting postCategoriesIds: %w", err)
	}

	for _, id := range categoriesIds {
		result[id] = []int{}
	}
	return result, nil
}

func (s *CommandGenerator) getPostCategoriesPages() (map[int]int, error) {

	result := make(map[int]int)

	categoriesIds, err := s.postCounter.GetCategoryIds()
	if err != nil {
		return nil, fmt.Errorf("error getting postCategoriesIds: %w", err)
	}

	for _, id := range categoriesIds {
		result[id] = 1
	}
	return result, nil
}

func (s *CommandGenerator) AddCommandsMainPageLastPage() {
	if len(s.postMainIds) > 0 {
		s.addCommandsMainPageToCommandArray()
	}
}
func (s *CommandGenerator) addCommandsCategoryPageLastPage() {
	for catId, postIds := range s.postCategoriesIds {
		if len(postIds) > 0 {
			s.addCommandsCategoryPageToCommandArray(postIds, catId)
		}
	}
}

// $this->addCommandsMainPage($commands, $post, $post_main_page, $post_main_ids);
func (s *CommandGenerator) AddCommandsMainPage(post *models.Post) {
	if post.Approve && post.AllowMain && post.Autor == "Admin" {
		s.postMainIds = append(s.postMainIds, post.ID)
	}
	if len(s.postMainIds) == newsPerPage {
		s.addCommandsMainPageToCommandArray()
	}
}

func (s *CommandGenerator) AddCommandsCategoryPage(post *models.Post) {
	s.fillPostCategoriesIds(post)
	for catId, postIds := range s.postCategoriesIds {
		if len(postIds) >= newsPerPage {
			s.addCommandsCategoryPageToCommandArray(postIds, catId)
		}
	}
}
func fileExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err == nil {
		return !info.IsDir(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
func (s *CommandGenerator) AddCommandsPostPage(post *models.Post) {
	if post.Approve {
		if s.isFullRebuild || !s.ExistsPostFile(post.ID) {
			s.Commands = append(s.Commands, s.getCommandPostPage(post))
			s.commandsPost++
		}

	} else {

		path := s.config.GetOutputPathPostPage(post)
		exists, err := fileExists(path)
		if err != nil {
			log.Fatal(err)
		}

		if exists {
			s.Commands = append(s.Commands, s.config.GetCommandDeletePostPage(post))
			s.deletedPostFiles++
		}

	}
}

//func (s *CommandGenerator) isExistPostFile(post *Post) bool {
//	s.config.GetOutputPathMainPage(post)
//	//$this->getOutputPathPostPage($post_id, $post_alt_name)
//}

// public function addCommandsMainPageToCommandArray(array &$commands, int &$post_main_page, array &$post_main_ids)
func (s *CommandGenerator) addCommandsMainPageToCommandArray() {

	// add command
	s.Commands = append(s.Commands, s.getCommandMainPage())
	// clean ids
	s.postMainIds = s.postMainIds[:0]
	// add current main page
	s.postMainPage++
	// add main commands counter
	s.commandsMain++
}
func (s *CommandGenerator) getCommandPostPage(post *models.Post) string {

	return fmt.Sprintf("%s %s post %d '%s' > %s",
		s.config.GetPHPBin(),
		s.config.GetIndexScript(),
		post.ID,
		post.AltName,
		s.config.GetOutputFilePostPage(post),
	)
}
func (s *CommandGenerator) getCommandMainPage() string {

	return fmt.Sprintf("%s %s main %d '%s' %d > %s",
		s.config.GetPHPBin(),
		s.config.GetIndexScript(),
		s.postMainPage,
		utils.IntSliceToString(s.postMainIds),
		s.postCounter.Main,
		s.config.GetOutputPathMainPage(s.postMainPage),
	)
}
func (s *CommandGenerator) getCommandCategoryPage(page int, postIds []int, categoryId int) string {

	catName := s.categoryNames[categoryId]
	return fmt.Sprintf("%s %s category %d '%s' '%s' %d > %s",
		s.config.GetPHPBin(),
		s.config.GetIndexScript(),
		page,
		utils.IntSliceToString(postIds),
		catName,
		s.postCounter.Categories[categoryId],
		s.config.GetOutputPathCategoryPage(page, catName),
	)
}
func (s *CommandGenerator) Generate() error {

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
		FROM dle_post
		ORDER BY fixed DESC, date DESC, id DESC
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

		var post models.Post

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
		s.PostProcessed++
		s.AddCommandsMainPage(&post)
		s.AddCommandsCategoryPage(&post)
		s.AddCommandsPostPage(&post)
		count++
	}
	s.AddCommandsMainPageLastPage()
	s.addCommandsCategoryPageLastPage()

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

	log.Printf("========== GENERATE COMMANDS ==========")
	log.Printf("COMMANDS generated:    %d", len(s.Commands))
	log.Printf("Total records:    %d", count)
	log.Printf("Query duration:   %s", queryDuration)
	log.Printf("First row:        %s", firstRowTime)
	log.Printf("Total duration:   %s", totalDuration)
	log.Printf("Records per sec:  %.2f", speed)
	log.Printf("====================================")

	return nil
}

func (s *CommandGenerator) fillPostCategoriesIds(post *models.Post) {

	if post.Approve && post.Autor == "Admin" {
		categoryIds := utils.CategoryStringToSlice(post.Category)
		for _, id := range categoryIds {
			s.postCategoriesIds[id] = append(s.postCategoriesIds[id], post.ID)
		}
	}
}

func (s *CommandGenerator) addCommandsCategoryPageToCommandArray(postIds []int, categoryId int) {

	page := s.postCategoriesPages[categoryId]

	if len(postIds) > newsPerPage {
		limitedPostIds := postIds[:10]
		overlimitedPostIds := postIds[10:]
		s.postCategoriesIds[categoryId] = overlimitedPostIds
		s.Commands = append(s.Commands, s.getCommandCategoryPage(page, limitedPostIds, categoryId))
	} else {
		s.Commands = append(s.Commands, s.getCommandCategoryPage(page, postIds, categoryId))
		s.postCategoriesIds[categoryId] = nil
	}
	s.postCategoriesPages[categoryId]++
	s.countCategory++

}
func (s *CommandGenerator) ExistsPostFile(id int) bool {
	_, exists := (s.existsPostFiles)[id]
	return exists
}
func (s *CommandGenerator) GetExistsPostFile() map[int]struct{} {
	return s.existsPostFiles
}
