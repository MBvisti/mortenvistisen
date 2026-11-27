package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"mortenvistisen/domains"
	"mortenvistisen/emails"
	"mortenvistisen/queue/jobs"

	"github.com/mbvlabs/andurel/pkg/postmand"
	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/riverqueue/river"
)

// ArticlePublicationQueue queues source-compatible marketing jobs with the
// article write. baseURL and sender are supplied by application configuration.
type ArticlePublicationQueue struct {
	articles        domains.Articles
	queue           storage.InsertQueue
	baseURL, sender string
}

func NewArticlePublicationQueue(articles domains.Articles, queue storage.InsertQueue, baseURL, sender string) ArticlePublicationQueue {
	return ArticlePublicationQueue{articles, queue, strings.TrimRight(baseURL, "/"), sender}
}

func (p ArticlePublicationQueue) EnqueueArticlePublication(ctx context.Context, tx storage.Tx, article domains.Article) error {
	subscribers, err := p.articles.InTx(tx).VerifiedSubscribers(ctx)
	if err != nil {
		return fmt.Errorf("find article notification subscribers: %w", err)
	}
	if len(subscribers) == 0 {
		return nil
	}
	if p.queue == nil {
		return fmt.Errorf("article publication queue is not configured")
	}
	unsubscribe := p.baseURL + "/TODO-unsubscribe"
	email := emails.ArticlePublished{Title: article.Title, Excerpt: article.Excerpt.String, ImageURL: article.ImageLink.String, UnsubscribeURL: unsubscribe}
	body, err := email.ToHTML()
	if err != nil {
		return fmt.Errorf("render article publication email: %w", err)
	}
	text, err := email.ToText()
	if err != nil {
		return fmt.Errorf("render article publication text: %w", err)
	}
	params := make([]river.InsertManyParams, 0, len(subscribers))
	for _, subscriber := range subscribers {
		params = append(params, river.InsertManyParams{Args: jobs.SendMarketingEmailArgs{Data: postmand.MarketingData{
			To: []string{subscriber.Email}, From: p.sender, Subject: "New article: " + article.Title,
			HTMLBody: body, TextBody: text, UnsubscribeURL: unsubscribe, Tags: []string{"article-published"},
			Metadata: map[string]string{"article_id": strconv.FormatInt(int64(article.ID), 10), "subscriber_id": strconv.FormatInt(int64(subscriber.ID), 10)},
		}}})
	}
	_, err = p.queue.InTx(tx).InsertMany(ctx, params)
	if err != nil {
		return fmt.Errorf("queue article publication emails: %w", err)
	}
	return nil
}
