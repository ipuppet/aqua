package cache

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMemoryCache_GetSetDel(t *testing.T) {
	ctx := context.Background()
	m := NewMemoryCache()

	err := m.Set(ctx, "k1", []byte("v1"), time.Minute)
	assert.NoError(t, err)

	val, err := m.Get(ctx, "k1")
	assert.NoError(t, err)
	assert.Equal(t, []byte("v1"), val)

	err = m.Del(ctx, "k1")
	assert.NoError(t, err)

	val, err = m.Get(ctx, "k1")
	assert.NoError(t, err)
	assert.Nil(t, val)
}

func TestMemoryCache_DelMatch(t *testing.T) {
	ctx := context.Background()
	m := NewMemoryCache()

	_ = m.Set(ctx, "blog:GetArticle:1", []byte("a"), time.Minute)
	_ = m.Set(ctx, "blog:GetArticle:2", []byte("b"), time.Minute)
	_ = m.Set(ctx, "other:key", []byte("c"), time.Minute)

	err := m.DelMatch(ctx, "blog:GetArticle:*")
	assert.NoError(t, err)

	val, _ := m.Get(ctx, "blog:GetArticle:1")
	assert.Nil(t, val)
	val, _ = m.Get(ctx, "blog:GetArticle:2")
	assert.Nil(t, val)
	val, _ = m.Get(ctx, "other:key")
	assert.Equal(t, []byte("c"), val)
}

func TestMemoryCache_Flush(t *testing.T) {
	ctx := context.Background()
	m := NewMemoryCache()

	_ = m.Set(ctx, "k1", []byte("v1"), time.Minute)
	err := m.Flush(ctx)
	assert.NoError(t, err)

	val, _ := m.Get(ctx, "k1")
	assert.Nil(t, val)
}

func TestMemoryCache_CompareAndSwap(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()
	_ = c.Set(ctx, "k", []byte("old"), time.Minute)
	swapped, err := c.CompareAndSwap(ctx, "k", []byte("wrong"), []byte("new"), time.Minute)
	if err != nil || swapped {
		t.Fatalf("mismatched compare must not swap: swapped=%v err=%v", swapped, err)
	}
	swapped, err = c.CompareAndSwap(ctx, "k", []byte("old"), []byte("new"), time.Minute)
	if err != nil || !swapped {
		t.Fatalf("matching compare should swap: swapped=%v err=%v", swapped, err)
	}
	got, _ := c.Get(ctx, "k")
	if string(got) != "new" {
		t.Fatalf("expected new value, got %q", got)
	}
	swapped, err = c.CompareAndSwap(ctx, "missing", []byte("x"), []byte("y"), time.Minute)
	if err != nil || swapped {
		t.Fatalf("missing key must not swap: swapped=%v err=%v", swapped, err)
	}
}
