package internal

import (
	"reflect"
	"testing"
	"time"
)

type input struct {
	key      string
	val      []byte
	addAfter time.Duration
}

type expected struct {
	key       string
	val       []byte
	exist     bool
	reapAfter time.Duration
}

func getCases(reapDuration time.Duration) ([]input, []expected) {
	inputs := []input{
		{
			key:      "foo",
			val:      []byte("foo"),
			addAfter: 1 * time.Second,
		},
		{
			key:      "bar",
			val:      []byte("bar"),
			addAfter: 2 * time.Second,
		},
	}
	expecteds := []expected{
		{
			key:       "foo",
			val:       []byte("foo"),
			exist:     true,
			reapAfter: inputs[0].addAfter + reapDuration,
		},
		{
			key:       "bar",
			val:       []byte("bar"),
			exist:     true,
			reapAfter: inputs[1].addAfter + reapDuration,
		},
		{
			key:       "baz",
			val:       []byte("baz"),
			exist:     false,
			reapAfter: 0 * time.Second,
		},
	}
	return inputs, expecteds
}

func addInputs(cache *Cache, inputs []input) {
	for _, input := range inputs {
		time.Sleep(input.addAfter)
		cache.Add(input.key, input.val)
	}
}

func TestGet(t *testing.T) {
	reapDuration := 10 * time.Second // long time so won't reaped
	inputs, expecteds := getCases(reapDuration)
	cache := NewCache(reapDuration)
	addInputs(cache, inputs)

	for _, expected := range expecteds {
		actualVal, actualExist := cache.Get(expected.key)

		if actualExist != expected.exist {
			t.Errorf("key: %s exist expected %t, actual %t",
				expected.key, expected.exist, actualExist)
		}
		if !actualExist {
			continue
		}
		if !reflect.DeepEqual(actualVal, expected.val) {
			t.Errorf("key: %s val expected %s, actual %s",
				expected.key, expected.val, actualVal)
		}
	}
}

func TestReapLoop(t *testing.T) {
	reapDuration := 2 * time.Second
	start := time.Now()
	inputs, expecteds := getCases(reapDuration)
	cache := NewCache(reapDuration)
	addInputs(cache, inputs)

	ticker := time.NewTicker(1 * time.Second)
	for range ticker.C {
		for _, expected := range expecteds {
			if !expected.exist {
				continue
			}
			isOldEntry := time.Since(cache.data[expected.key].createdAt) >= expected.reapAfter+1*time.Second // +1 in case on that tick, not reaped
			_, isExist := cache.Get(expected.key)

			if !isOldEntry && !isExist {
				t.Errorf("key: %s expected to be reaped after %s, but already not exist after %s",
					expected.key, expected.reapAfter.String(), time.Since(start).String())
			}
			if isOldEntry && isExist {
				t.Errorf("key: %s expected to be reaped after %s, but still exist after %s",
					expected.key, expected.reapAfter.String(), time.Since(start).String())
			}
		}
		if len(cache.data) == 0 || time.Since(start) >= reapDuration+1*time.Second {
			return
		}
	}
}
