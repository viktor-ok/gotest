package mapa

import "testing"

func TestSearch(t *testing.T) {
	dictionary := Dictionary{"test": "text of the test"}

	t.Run("known word", func(t *testing.T) {
		got, _ := dictionary.Search("test")
		want := "text of the test"

		assertStrings(t, got, want)
	})

	t.Run("unknown the word", func(t *testing.T) {
		_, err := dictionary.Search("unknown")

		if err == nil {
			t.Fatal("expected to get an error.")
		}

		assertError(t, err, ErrNotFound)
	})
}

func TestAdd(t *testing.T) {
	t.Run("new word", func(t *testing.T) {
		dictionary := Dictionary{}
		key := "hello"
		val := "good morning hava a great day"

		err := dictionary.Add(key, val)

		assertError(t, err, nil)
		assertDefinition(t, dictionary, key, val)
	})

	t.Run("existing word", func(t *testing.T) {
		key := "hello"
		val := "good morning hava a great day"
		dictionary := Dictionary{key: val}

		err := dictionary.Add(key, "new frases")

		assertError(t, err, ErrWordExists)
		assertDefinition(t, dictionary, key, val)
	})
}

func TestUpdate(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		word := "great"
		definition := "Good Morning"
		newDefinition := "Good Night"
		dictionary := Dictionary{word: definition}

		err := dictionary.Update(word, newDefinition)

		assertError(t, err, nil)
		assertDefinition(t, dictionary, word, newDefinition)
	})

	t.Run("key out of stock", func(t *testing.T) {
		word := "light"
		definition := "ok"
		dictionary := Dictionary{}

		err := dictionary.Update(word, definition)

		assertError(t, err, ErrWordDoesNotExist)
	})
}

func TestDelete(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		key := "permanent"
		dictionary := Dictionary{key: "hello today is a great day"}

		err := dictionary.Delete(key)
		assertError(t, err, nil)

		_, err = dictionary.Search(key)
		assertError(t, err, ErrNotFound)
	})

	t.Run("non-existing word", func(t *testing.T) {
		dictionary := Dictionary{}

		err := dictionary.Delete("hello")

		assertError(t, err, ErrWordDoesNotExist)
	})
}

// ----------------------------------------------------------------------------|
// helpers

func assertDefinition(t testing.TB, dictionary Dictionary, key, value string) {
	t.Helper()

	val, err := dictionary.Search(key)
	if err != nil {
		t.Error("should find added word")
	}

	assertStrings(t, val, value)
}

func assertError(t testing.TB, goterr, want error) {
	t.Helper()

	if goterr != want {
		t.Errorf("got error %q and want %q", goterr, ErrNotFound)
	}
}

func assertStrings(t testing.TB, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("got %q and want %q", got, want)
	}
}
