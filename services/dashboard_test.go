package services_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/migrations"
	"mortenvistisen/services"

	"github.com/mbvlabs/andurel/pkg/storage/storagetest"
)

func TestDashboardRead(t *testing.T) {
	cluster, err := storagetest.NewCluster(context.Background())
	if err != nil {
		t.Skipf("start postgres container: %v", err)
	}
	defer cluster.Close(context.Background())
	db := cluster.NewTestDB(t, migrations.Migrations, ".")
	ctx := t.Context()
	subscribers := domains.NewSubscribers(db)
	articles := domains.NewArticles(db)
	newsletters := domains.NewNewsletters(db)
	dashboard := services.NewDashboard(subscribers, articles, newsletters)
	empty, err := dashboard.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Stats != (services.DashboardStats{}) || empty.Subscribers == nil || empty.Articles == nil || empty.Newsletters == nil {
		t.Fatalf("empty dashboard: %+v", empty)
	}
	for i := range 7 {
		if _, err := subscribers.Save(ctx, domains.Subscriber{
			Email:        domains.NullString{String: fmt.Sprintf("subscriber%d@example.com", i), Valid: true},
			SubscribedAt: domains.NullTime{Time: time.Now(), Valid: true},
			IsVerified:   domains.NullBool{Bool: i%2 == 0, Valid: true},
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := articles.Create(ctx, domains.Article{Title: fmt.Sprintf("article%d", i), Slug: fmt.Sprintf("article%d", i)}); err != nil {
			t.Fatal(err)
		}
		if _, err := newsletters.Save(ctx, domains.Newsletter{
			Title: fmt.Sprintf("newsletter%d", i),
			Slug:  domains.NullString{String: fmt.Sprintf("newsletter%d", i), Valid: true},
		}); err != nil {
			t.Fatal(err)
		}
	}
	data, err := dashboard.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if data.Stats != (services.DashboardStats{Subscribers: 7, Articles: 7, Newsletters: 7}) {
		t.Fatalf("stats: %+v", data.Stats)
	}
	if len(data.Subscribers) != 5 || len(data.Articles) != 5 || len(data.Newsletters) != 5 {
		t.Fatalf("unexpected list sizes: %+v", data)
	}
	for i := range 5 {
		n := 6 - i
		if data.Subscribers[i].Email.String != fmt.Sprintf("subscriber%d@example.com", n) ||
			data.Articles[i].Title != fmt.Sprintf("article%d", n) ||
			data.Newsletters[i].Title != fmt.Sprintf("newsletter%d", n) {
			t.Fatalf("wrong order at %d: %+v", i, data)
		}
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := dashboard.Read(cancelled); err == nil {
		t.Fatal("expected error for cancelled context")
	}
}
