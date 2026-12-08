package dao

import "strconv"

// Blog read-model cache keys.
//
// Both the read path (FetchWithCache) and the invalidation path (DelMatch in
// service logic) must use these helpers. A previous separator drift between
// "blog:GetArticle" and "blog.GetArticle" made every invalidation a silent
// no-op, leaving the article list stale for its 24h TTL.
const (
	cacheKeyArticlePrefix     = "blog:GetArticle:"
	cacheKeyArticleTagsPrefix = "blog:GetArticleTags:"
	cacheKeyContextPrefix     = "blog:GetContext:"
	cacheKeyArticlesPrefix    = "blog:GetArticles:"

	// CacheKeyCount is the article count cache key.
	CacheKeyCount = "blog:GetCount"
	// CacheKeyLastAid is the latest article id cache key.
	CacheKeyLastAid = "blog:GetLastAid"
	// CacheKeyTags is the tag list cache key.
	CacheKeyTags = "blog:GetTags"
)

// CacheKeyArticle returns the cache key of a single article.
func CacheKeyArticle(aid int) string {
	return cacheKeyArticlePrefix + strconv.Itoa(aid)
}

// CacheKeyArticleTags returns the cache key of the tags of a single article.
func CacheKeyArticleTags(aid int) string {
	return cacheKeyArticleTagsPrefix + strconv.Itoa(aid)
}

// CacheKeyContext returns the cache key of an article's context entry.
func CacheKeyContext(aid int) string {
	return cacheKeyContextPrefix + strconv.Itoa(aid)
}

// CacheKeyArticles returns the cache key of one article list page.
func CacheKeyArticles(offset, limit int) string {
	return cacheKeyArticlesPrefix + strconv.Itoa(offset) + ":" + strconv.Itoa(limit)
}

// Invalidation patterns matching the keys above.
const (
	CachePatternArticles    = cacheKeyArticlesPrefix + "*"
	CachePatternArticle     = cacheKeyArticlePrefix + "*"
	CachePatternArticleTags = cacheKeyArticleTagsPrefix + "*"
	CachePatternContext     = cacheKeyContextPrefix + "*"
	CachePatternCount       = CacheKeyCount + "*"
	CachePatternLastAid     = CacheKeyLastAid + "*"
	CachePatternTags        = CacheKeyTags + "*"
)
