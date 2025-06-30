package repository

import (
	"context"
	"route256/cart/internal/domain/model"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddItem(t *testing.T) {
	t.Parallel()
	var (
		ctx    = context.Background()
		repo   = NewInMemoryRepository()
		userid = model.UserID(1)
		item   = model.CartItem{
			Sku:   1,
			Name:  "Test Item",
			Count: 1,
			Price: 1,
		}
	)
	err := repo.AddItem(ctx, userid, item)
	require.NoError(t, err)

	assert.Len(t, repo.storage, 1, "storage should contain one user")

	cart, exists := repo.storage[userid]
	require.True(t, exists, "user cart should exist")

	assert.Len(t, cart.Items, 1, "cart should contain one item")

	assert.Equal(t, item, cart.Items[0], "added item should match expected")
}

func TestGetCart(t *testing.T) {
	t.Parallel()
	var (
		ctx    = context.Background()
		repo   = NewInMemoryRepository()
		userid = model.UserID(1)
		item   = model.CartItem{
			Sku:   1,
			Name:  "Test Item",
			Count: 1,
			Price: 1,
		}
	)
	err := repo.AddItem(ctx, userid, item)
	require.NoError(t, err)

	got, err := repo.GetCart(ctx, userid)
	require.NoError(t, err, "GetCart should return no error")

	assert.Len(t, got.Items, 1, "GetCart should contain one item")

	assert.Equal(t, got.Items[0], item, "GetCart item should match expected")
}

func TestGetCart_Group(t *testing.T) {
	t.Parallel()
	var (
		ctx    = context.Background()
		userid = model.UserID(1)
		item   = model.CartItem{
			Sku:   1,
			Name:  "Test Item",
			Count: 1,
			Price: 1,
		}
	)

	t.Run("single item", func(t *testing.T) {
		t.Parallel()
		repo := NewInMemoryRepository()
		item := item
		err := repo.AddItem(ctx, userid, item)
		require.NoError(t, err)

		got, err := repo.GetCart(ctx, userid)
		require.NoError(t, err, "GetCart should return no error")

		assert.Len(t, got.Items, 1, "GetCart should contain one item")

		assert.Equal(t, got.Items[0], item, "GetCart item should match expected")
	})

	t.Run("multiple items", func(t *testing.T) {
		t.Parallel()
		repo := NewInMemoryRepository()
		item1 := item
		item1.Price = 10
		err := repo.AddItem(ctx, userid, item1)
		require.NoError(t, err, "Add First Item to User 1 should return no error")

		item2 := item
		userid1 := model.UserID(2)
		item2.Count = 2
		err = repo.AddItem(ctx, userid1, item2)
		require.NoError(t, err, "Add Second Item to User 2 should return no error")

		item3 := item
		item3.Sku = 2
		err = repo.AddItem(ctx, userid1, item3)
		require.NoError(t, err, "Add Third Item to User 2 should return no error")

		got, err := repo.GetCart(ctx, userid)
		require.NoError(t, err, "GetCart should return no error")
		assert.Len(t, got.Items, 1, "GetCart for User 1 should contain one item")

		got1, err := repo.GetCart(ctx, userid1)
		require.NoError(t, err, "GetCart should return no error")
		assert.Len(t, got1.Items, 2, "GetCart for User 2 should contain 2 items")
		assert.ElementsMatch(t, []model.CartItem{item2, item3}, got1.Items, "User 2 Items mismatch")

		err = repo.AddItem(ctx, userid1, item2)
		require.NoError(t, err, "Add Second Item to User 2 should return no error")
		got1, err = repo.GetCart(ctx, userid1)
		require.NoError(t, err, "GetCart should return no error")
		assert.Equal(t, item2.Count+item2.Count, got1.Items[0].Count, "Item count mismatch")
	})

	t.Run("no found cart", func(t *testing.T) {
		t.Parallel()
		repo := NewInMemoryRepository()
		got, err := repo.GetCart(ctx, userid)

		assert.ErrorIs(t, err, nil)
		assert.Nil(t, got, "check cart")
	})
}

func TestConcurrentAddItemRace(t *testing.T) {
	t.Parallel()
	var (
		repo   = NewInMemoryRepository()
		ctx    = context.Background()
		userid = model.UserID(1)
		item   = model.CartItem{
			Sku:   1,
			Name:  "Test Item",
			Count: 1,
			Price: 1,
		}
	)
	var wg sync.WaitGroup
	numGoroutines := 100
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			if err := repo.AddItem(ctx, userid, item); err != nil {
				t.Errorf("Add Item to User 1 should return no error")
			}
		}()
	}
	wg.Wait()

	cart, err := repo.GetCart(ctx, userid)
	require.NoError(t, err, "check get cart error")
	require.Len(t, cart.Items, 1, "check get cart items")
	assert.Equal(t, int64(item.Count)*int64(numGoroutines), int64(cart.Items[0].Count), "Item count mismatch")
}

func TestRemoveItem(t *testing.T) {
	t.Parallel()
	var (
		ctx    = context.Background()
		repo   = NewInMemoryRepository()
		userid = model.UserID(1)
		item1  = model.CartItem{
			Sku:   1,
			Name:  "Test Item 1",
			Count: 1,
			Price: 10,
		}
		item2 = model.CartItem{
			Sku:   2,
			Name:  "Test Item 2",
			Count: 2,
			Price: 20,
		}
	)

	err := repo.AddItem(ctx, userid, item1)
	require.NoError(t, err)
	err = repo.AddItem(ctx, userid, item2)
	require.NoError(t, err)

	cart, err := repo.GetCart(ctx, userid)
	require.NoError(t, err)
	assert.Len(t, cart.Items, 2, "cart should contain 2 items initially")

	t.Run("remove existing item", func(t *testing.T) {
		t.Parallel()
		repo := NewInMemoryRepository()

		err := repo.AddItem(ctx, userid, item1)
		require.NoError(t, err)
		err = repo.AddItem(ctx, userid, item2)
		require.NoError(t, err)

		err = repo.RemoveItem(ctx, userid, item1.Sku)
		require.NoError(t, err)

		cart, err := repo.GetCart(ctx, userid)
		require.NoError(t, err)

		assert.Len(t, cart.Items, 1, "cart should contain 1 item after removal")
		assert.Equal(t, item2, cart.Items[0], "remaining item should be item2")
	})

	t.Run("remove non-existing item", func(t *testing.T) {
		t.Parallel()

		repo := NewInMemoryRepository()

		err := repo.AddItem(ctx, userid, item1)
		require.NoError(t, err)
		err = repo.AddItem(ctx, userid, item2)
		require.NoError(t, err)

		err = repo.RemoveItem(ctx, userid, 999)
		require.NoError(t, err)

		cart, err := repo.GetCart(ctx, userid)
		require.NoError(t, err)

		assert.Len(t, cart.Items, 2, "cart should still contain 1 item")
	})

	t.Run("remove from non-existing user", func(t *testing.T) {
		t.Parallel()

		repo := NewInMemoryRepository()

		err := repo.AddItem(ctx, userid, item1)
		require.NoError(t, err)
		err = repo.AddItem(ctx, userid, item2)
		require.NoError(t, err)

		err = repo.RemoveItem(ctx, model.UserID(999), item1.Sku)
		require.NoError(t, err)

		cart, err := repo.GetCart(ctx, userid)
		require.NoError(t, err)
		assert.Len(t, cart.Items, 2, "original user's cart should remain unchanged")
	})
}

func TestRemoveCart(t *testing.T) {
	t.Parallel()
	var (
		ctx    = context.Background()
		repo   = NewInMemoryRepository()
		userid = model.UserID(1)
		item   = model.CartItem{
			Sku:   1,
			Name:  "Test Item",
			Count: 1,
			Price: 10,
		}
	)

	t.Run("remove cart with items", func(t *testing.T) {
		t.Parallel()

		err := repo.AddItem(ctx, userid, item)
		require.NoError(t, err)

		cart, err := repo.GetCart(ctx, userid)
		require.NoError(t, err)
		require.Len(t, cart.Items, 1, "cart should contain 1 item initially")

		err = repo.RemoveCart(ctx, userid)
		require.NoError(t, err)

		cart, err = repo.GetCart(ctx, userid)
		require.NoError(t, err)
		assert.Len(t, cart.Items, 0, "cart should be empty after removal")
	})

	t.Run("remove empty cart", func(t *testing.T) {
		t.Parallel()

		emptyUser := model.UserID(2)

		_, err := repo.GetCart(ctx, emptyUser)
		require.NoError(t, err)

		err = repo.RemoveCart(ctx, emptyUser)
		require.NoError(t, err)

		cart, err := repo.GetCart(ctx, emptyUser)
		require.NoError(t, err)
		require.Empty(t, cart)
	})

	t.Run("remove non-existing user cart", func(t *testing.T) {
		t.Parallel()

		nonExistingUser := model.UserID(999)

		err := repo.RemoveCart(ctx, nonExistingUser)
		require.NoError(t, err)

		_, err = repo.GetCart(ctx, nonExistingUser)
		require.NoError(t, err)
	})
}

func TestInMemoryRepository_ConcurrentAddRemove(t *testing.T) {
	t.Parallel()
	repo := NewInMemoryRepository()
	ctx := context.Background()
	user := model.UserID(1)
	item := model.CartItem{Sku: 1, Name: "Test", Count: 1, Price: 100}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			_ = repo.AddItem(ctx, user, item)
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			_ = repo.RemoveItem(ctx, user, item.Sku)
		}
	}()

	wg.Wait()

	cart, err := repo.GetCart(ctx, user)
	require.NoError(t, err)

	if len(cart.Items) == 0 {
		t.Log("Cart is empty, which is valid if removes >= adds")
	} else {
		assert.Equal(t, 1, len(cart.Items))
		count := cart.Items[0].Count
		assert.Greater(t, count, uint32(0))
		assert.LessOrEqual(t, count, uint32(100))
		t.Logf("Cart has item with count: %d", count)
	}
}
