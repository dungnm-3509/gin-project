package repositories

import (
	"github.com/chavis/sun-prj2-gin/internal/models"
	"gorm.io/gorm"
)

type ArticleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) Create(article *models.Article) error {
	return r.db.Create(article).Error
}

func (r *ArticleRepository) FindBySlug(slug string) (*models.Article, error) {
	var article models.Article
	err := r.db.Preload("Author").Preload("Tags").Where("slug = ?", slug).First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *ArticleRepository) Update(article *models.Article) error {
	return r.db.Save(article).Error
}

func (r *ArticleRepository) Delete(article *models.Article) error {
	return r.db.Delete(article).Error
}

func (r *ArticleRepository) List(tag, author, favorited string, limit, offset int) ([]models.Article, int64, error) {
	var articles []models.Article
	var count int64

	query := r.db.Model(&models.Article{}).Preload("Author").Preload("Tags")

	if tag != "" {
		query = query.Joins("JOIN article_tags ON article_tags.article_id = articles.id").
			Joins("JOIN tags ON tags.id = article_tags.tag_id").
			Where("tags.name = ?", tag)
	}

	if author != "" {
		query = query.Joins("JOIN users ON users.id = articles.author_id").
			Where("users.username = ?", author)
	}

	if favorited != "" {
		query = query.Joins("JOIN user_favorites ON user_favorites.article_id = articles.id").
			Joins("JOIN users ON users.id = user_favorites.user_id").
			Where("users.username = ?", favorited)
	}

	query.Count(&count)
	err := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&articles).Error

	return articles, count, err
}

func (r *ArticleRepository) Feed(userID uint, limit, offset int) ([]models.Article, int64, error) {
	var articles []models.Article
	var count int64

	query := r.db.Model(&models.Article{}).Preload("Author").Preload("Tags").
		Joins("JOIN user_followers ON user_followers.user_id = articles.author_id").
		Where("user_followers.follower_id = ?", userID)

	query.Count(&count)
	err := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&articles).Error

	return articles, count, err
}

func (r *ArticleRepository) FindOrCreateTags(tagNames []string) ([]*models.Tag, error) {
	var tags []*models.Tag
	for _, name := range tagNames {
		var tag models.Tag
		if err := r.db.Where("name = ?", name).FirstOrCreate(&tag, models.Tag{Name: name}).Error; err != nil {
			return nil, err
		}
		tags = append(tags, &tag)
	}
	return tags, nil
}

func (r *ArticleRepository) ListTags() ([]string, error) {
	var tags []string
	err := r.db.Model(&models.Tag{}).Pluck("name", &tags).Error
	return tags, err
}

func (r *ArticleRepository) IsFavorited(userID, articleID uint) bool {
	var count int64
	r.db.Table("user_favorites").Where("user_id = ? AND article_id = ?", userID, articleID).Count(&count)
	return count > 0
}

func (r *ArticleRepository) Favorite(userID, articleID uint) error {
	err := r.db.Exec("INSERT INTO user_favorites (user_id, article_id) VALUES (?, ?)", userID, articleID).Error
	if err == nil {
		r.db.Model(&models.Article{}).Where("id = ?", articleID).UpdateColumn("favorites_count", gorm.Expr("favorites_count + 1"))
	}
	return err
}

func (r *ArticleRepository) Unfavorite(userID, articleID uint) error {
	err := r.db.Exec("DELETE FROM user_favorites WHERE user_id = ? AND article_id = ?", userID, articleID).Error
	if err == nil {
		r.db.Model(&models.Article{}).Where("id = ?", articleID).UpdateColumn("favorites_count", gorm.Expr("favorites_count - 1"))
	}
	return err
}
