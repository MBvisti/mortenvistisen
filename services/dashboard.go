package services

import (
	"context"

	"mortenvistisen/domains"
)

type Dashboard struct {
	subscribers domains.Subscribers
	articles    domains.Articles
	newsletters domains.Newsletters
}

func NewDashboard(subscribers domains.Subscribers, articles domains.Articles, newsletters domains.Newsletters) Dashboard {
	return Dashboard{subscribers, articles, newsletters}
}

type DashboardStats struct{ Subscribers, Articles, Newsletters int64 }

type DashboardData struct {
	Stats       DashboardStats
	Subscribers []domains.Subscriber
	Articles    []domains.Article
	Newsletters []domains.Newsletter
}

func (d Dashboard) Read(ctx context.Context) (DashboardData, error) {
	subscribers, err := d.subscribers.Paginate(ctx, 1, 5)
	if err != nil {
		return DashboardData{}, err
	}
	articles, err := d.articles.Paginate(ctx, domains.ArticleFilter{}, 1, 5)
	if err != nil {
		return DashboardData{}, err
	}
	newsletters, err := d.newsletters.Paginate(ctx, 1, 5)
	if err != nil {
		return DashboardData{}, err
	}
	return DashboardData{
		Stats: DashboardStats{
			Subscribers: subscribers.TotalCount,
			Articles:    articles.TotalCount,
			Newsletters: newsletters.TotalCount,
		},
		Subscribers: subscribers.Items,
		Articles:    articles.Articles,
		Newsletters: newsletters.Newsletters,
	}, nil
}
