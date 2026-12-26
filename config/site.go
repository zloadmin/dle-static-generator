package config

import (
	"dle-static-generator/models"
	"fmt"
)

func (s *SiteConfig) GetConfig() *SiteConfig {
	return s
}

func (s *SiteConfig) IsConfigExists() bool {
	return s != nil && s.Folder != ""
}

func (s *SiteConfig) GetSiteName() string {
	return s.siteName
}

func (s *SiteConfig) GetSiteNameOriginal() string {
	return s.siteName + "_original"
}

func (s *SiteConfig) GetFullSiteName() string {
	return fmt.Sprintf("Site: %s.", s.siteName)
}
func (s *SiteConfig) GetPHPBin() string {
	return s.PHP
}
func (s *SiteConfig) GetIndexScript() string {
	return fmt.Sprintf("%s/index.php server", s.Folder)
}
func (s *SiteConfig) GetGeneralFolder() string {
	return fmt.Sprintf("%s/static/%s", s.StoreFolder, s.siteName)
}
func (s *SiteConfig) GetOutputFileMainPage(page int) string {
	return fmt.Sprintf("main_page_%d.html", page)
}
func (s *SiteConfig) getOutputFileCategoryPage(page int, catName string) string {
	return fmt.Sprintf("category_page_%d_%s.html", page, catName)
}
func (s *SiteConfig) GetOutputFilePostPage(post *models.Post) string {
	return fmt.Sprintf("post_page_%d_%s.html", post.ID, post.AltName)
}

func (s *SiteConfig) GetMainPagesFolder() string {
	return fmt.Sprintf("%s/tmp_main_%s", s.GetGeneralFolder(), s.SessionName)
}
func (s *SiteConfig) GetCategoryPagesFolder() string {
	return fmt.Sprintf("%s/tmp_category_%s", s.GetGeneralFolder(), s.SessionName)
}
func (s *SiteConfig) GetOriginalPostPagesFolder() string {
	return fmt.Sprintf("%s/post", s.GetGeneralFolder())
}
func (s *SiteConfig) GetOutputPathMainPage(page int) string {
	return fmt.Sprintf("%s/%s", s.GetMainPagesFolder(), s.GetOutputFileMainPage(page))
}

func (s *SiteConfig) GetOutputPathPostPage(post *models.Post) string {
	return fmt.Sprintf("%s/%s", s.GetOriginalPostPagesFolder(), s.GetOutputFilePostPage(post))
}
func (s *SiteConfig) GetCommandDeletePostPage(post *models.Post) string {
	return fmt.Sprintf("rm %s", s.GetOutputPathPostPage(post))
}

func (s *SiteConfig) GetOutputPathCategoryPage(page int, catName string) string {
	return fmt.Sprintf("%s/%s", s.GetCategoryPagesFolder(), s.getOutputFileCategoryPage(page, catName))
}

//func (s *SiteConfig) SiteConfig(key string) any {
//	switch key {
//	case "folder":
//		return s.Folder
//	case "php":
//		return s.PHP
//	case "database":
//		return s.Database
//	case "database_original":
//		return s.DatabaseOriginal
//	default:
//		return nil
//	}
//}
