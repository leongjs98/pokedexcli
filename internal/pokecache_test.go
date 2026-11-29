package internal

import "testing"

func TestGet(t *testing.T) {
	inputs := map[string][]byte{
		"foo": []byte("foo"),
		"bar": []byte("bar"),
	}
	expected := []struct {
		data  map[string][]byte
		exist bool
	}{
		{
			data: map[string][]byte{
				"foo": []byte("foo"),
			},
			exist: true,
		},
		{
			data: map[string][]byte{
				"bar": []byte("bar"),
			},
			exist: true,
		},
		{
			data: map[string][]byte{
				"baz": []byte("baz"),
			},
			exist: false,
		},
	}

	cache := NewCache()
	for key := range inputs {
		cache.Add(key, inputs[key])
	}

	for _, exp := range expected {
		data := exp.data
		exist := exp.exist
		for key := range data {
			actualData, actualExist := cache.Get(key)

			if actualExist != exist {
				t.Errorf("exist expected %t, actual %t", exist, actualExist)
			} else {
				continue
			}
			if string(actualData) != string(data[key]) {
				t.Errorf("data expected %s, actual %s", data[key], actualData)
			}
		}
	}
}
