package dao

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Pin the on-wire cache keys. Redis DelMatch treats patterns literally, so the
// separator is part of the contract between readers and invalidators.
func TestCacheKeys(t *testing.T) {
	assert.Equal(t, "blog:GetArticle:7", CacheKeyArticle(7))
	assert.Equal(t, "blog:GetArticleTags:7", CacheKeyArticleTags(7))
	assert.Equal(t, "blog:GetContext:7", CacheKeyContext(7))
	assert.Equal(t, "blog:GetArticles:0:10", CacheKeyArticles(0, 10))
	assert.Equal(t, "blog:GetCount", CacheKeyCount)
	assert.Equal(t, "blog:GetLastAid", CacheKeyLastAid)
	assert.Equal(t, "blog:GetTags", CacheKeyTags)

	assert.Equal(t, "blog:GetArticle:*", CachePatternArticle)
	assert.Equal(t, "blog:GetArticleTags:*", CachePatternArticleTags)
	assert.Equal(t, "blog:GetContext:*", CachePatternContext)
	assert.Equal(t, "blog:GetArticles:*", CachePatternArticles)
	assert.Equal(t, "blog:GetCount*", CachePatternCount)
	assert.Equal(t, "blog:GetLastAid*", CachePatternLastAid)
	assert.Equal(t, "blog:GetTags*", CachePatternTags)
}
