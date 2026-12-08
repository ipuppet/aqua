package logic

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ipuppet/aqua/server/pkg/infra/cache"
	"github.com/ipuppet/aqua/server/pkg/infra/logutil"
	"github.com/ipuppet/aqua/server/services/blog/dao"
	blog "github.com/ipuppet/aqua/server/services/blog/domain"
)

// These are the actual keys written by services/blog/dao. A write operation must
// evict every one of them, otherwise the public/admin article list stays stale
// for the full 24h TTL.
func TestCreateArticleInvalidatesReadCaches(t *testing.T) {
	ctx := logutil.WithLogger(context.Background(), slog.Default())
	mem := cache.NewMemoryCache()

	cachedKeys := []string{
		dao.CacheKeyArticles(0, 10),
		dao.CacheKeyArticle(1),
		dao.CacheKeyArticleTags(1),
		dao.CacheKeyContext(1),
		dao.CacheKeyCount,
		dao.CacheKeyLastAid,
	}
	for _, key := range cachedKeys {
		require.NoError(t, mem.Set(ctx, key, []byte("cached"), time.Hour))
	}
	require.NoError(t, mem.Set(ctx, "unrelated:key", []byte("keep"), time.Hour))

	adminRepo := &managementRepoStub{
		cacheFn: func() cache.Store { return mem },
		createArticleFn: func(context.Context, *blog.Article) (int, error) {
			return 42, nil
		},
	}
	svc := NewManagementService(adminRepo, adminRepo, &articleRepoStub{}, &indexerStub{})

	_, err := svc.CreateArticle(ctx, &blog.Article{Title: "New", Markdown: "body"})
	require.NoError(t, err)

	for _, key := range cachedKeys {
		got, err := mem.Get(ctx, key)
		require.NoError(t, err)
		assert.Nil(t, got, "cache key should be invalidated: %s", key)
	}

	unrelated, err := mem.Get(ctx, "unrelated:key")
	require.NoError(t, err)
	assert.NotNil(t, unrelated, "unrelated keys must not be touched")
}

func TestCreateTagInvalidatesTagCaches(t *testing.T) {
	ctx := logutil.WithLogger(context.Background(), slog.Default())
	mem := cache.NewMemoryCache()

	cachedKeys := []string{
		dao.CacheKeyTags,
		dao.CacheKeyArticle(1),
		dao.CacheKeyArticles(0, 10),
		dao.CacheKeyArticleTags(1),
	}
	for _, key := range cachedKeys {
		require.NoError(t, mem.Set(ctx, key, []byte("cached"), time.Hour))
	}

	adminRepo := &managementRepoStub{
		cacheFn:     func() cache.Store { return mem },
		createTagFn: func(context.Context, string) error { return nil },
	}
	svc := NewManagementService(adminRepo, adminRepo, &articleRepoStub{}, &indexerStub{})

	require.NoError(t, svc.CreateTag(ctx, "New Tag"))

	for _, key := range cachedKeys {
		got, err := mem.Get(ctx, key)
		require.NoError(t, err)
		assert.Nil(t, got, "cache key should be invalidated: %s", key)
	}
}
