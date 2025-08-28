package service

import (
	"io"
	"log/slog"
	"math/rand"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/dentamuhajir/go-backend-app/internal/model"
	"github.com/dentamuhajir/go-backend-app/internal/repository"
	"github.com/dentamuhajir/go-backend-app/internal/util"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
)

type ArticleService struct {
	ArticleRepo *repository.ArticleRepository
}

func NewArticleService(r *repository.ArticleRepository) *ArticleService {
	return &ArticleService{
		ArticleRepo: r,
	}
}

func (s *ArticleService) SeedingArticle(total int) error {
	fake := faker.New()

	var articles []model.Article

	for i := 0; i < total; i++ {
		// We get a random duration (0-168 hours) and subtract it from the current time.
		randomDuration := time.Duration(rand.Int63n(7*24)) * time.Hour
		createdAt := time.Now().Add(-randomDuration)
		article := model.Article{
			Title:    fake.Lorem().Sentence(5),
			Content:  fake.Lorem().Text(3),
			Image:    util.ToSlug(fake.Company().JobTitle()) + ".jpg",
			CreateAt: createdAt,
		}

		articles = append(articles, article)

		slog.Info("Data Article", "data", article)

	}

	batchSize := 100
	return s.ArticleRepo.CreateInBatch(articles, batchSize)
}

func (s *ArticleService) GetArticles(page, pageSize int) ([]model.Article, error) {
	// filter and sanitize input then set default
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	_, err := s.ArticleRepo.CountArticle()

	if err != nil {
		slog.Error("Failed to count articles", "error", err)
		//return nil, err
	}

	// 3. Calculate pagination metadata.
	//totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))
	offset := (page - 1) * pageSize

	articles, err := s.ArticleRepo.GetArticles(pageSize, offset)

	if err != nil {
		return nil, err
	}

	return articles, nil

}

func (s *ArticleService) StoreImage(title, content string, file multipart.File, header *multipart.FileHeader) (model.Article, error) {
	uploadDir := "assets/images/article/"

	// Check if directory exists
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.MkdirAll(uploadDir, 0755)
	}

	// Create a filename by using UUID
	fileName := uuid.New().String() + filepath.Ext(header.Filename)

	filePath := filepath.Join(uploadDir, fileName)

	// 4. Buat file baru di path yang ditentukan
	dst, err := os.Create(filePath)
	if err != nil {
		return model.Article{}, err
	}

	// 5. Salin data gambar ke file lokal
	if _, err := io.Copy(dst, file); err != nil {
		return model.Article{}, err
	}

	defer dst.Close()

	article := model.Article{
		Title:   title,
		Content: content,
		Image:   fileName,
	}

	return article, nil

}
