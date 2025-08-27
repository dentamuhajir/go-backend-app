package service

import (
	"crypto/rand"
	"log/slog"
	"time"

	"github.com/dentamuhajir/go-backend-app/internal/model"
	"github.com/dentamuhajir/go-backend-app/internal/repository"
	"github.com/dentamuhajir/go-backend-app/internal/util"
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

func (s *ArticleService) SeedingArticle() error {
	fake := faker.New()

	for i := 0; i < 4; i++ {
		// We get a random duration (0-168 hours) and subtract it from the current time.
		randomDuration := time.Duration(rand.Int63n(7*24)) * time.Hour
		createdAt := time.Now().Add(-randomDuration)
		article := model.Article{
			Title:    fake.Lorem().Sentence(5),
			Content:  fake.Lorem().Text(3),
			Image:    util.ToSlug(fake.Company().JobTitle()) + ".jpg",
			CreateAt: createdAt,
		}

		slog.Info("Data Article", "data", article)

	}
	return nil
	//return s.ArticleRepo.Create(&article)
}
