package routes

import "testing"

func TestPostRoutes(t *testing.T) {
	if got := PostIndex.Path(); got != "/posts" {
		t.Errorf("PostIndex.Path() = %q", got)
	}
	if got := PostShow.URL("hello"); got != "/posts/hello" {
		t.Errorf("PostShow.URL() = %q", got)
	}
}
