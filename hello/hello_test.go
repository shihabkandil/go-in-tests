package main

import "testing"

func TestHello(t *testing.T){
	t.Run("saying hello to someone",func (t *testing.T){
		got := Hello("Shihab","")
		want := "Hello Shihab"

		assertCorrectMessage(t,got,want)
	})

	t.Run("saying 'Hello World' when empty string is supplied",func (t *testing.T){
		got:= Hello("","")
		want:= "Hello World"
		assertCorrectMessage(t,got,want)
	})

	t.Run("saying hello in spanish language",func (t *testing.T){
		got:= Hello("Shihab","Spanish")
		want:= "Hola Shihab"

		assertCorrectMessage(t,got,want)
	})

	t.Run("saying hello in english if supplied lanugage not supported",func (t *testing.T){
		got:= Hello("Shihab","French")
		want:= "Hello Shihab"

		assertCorrectMessage(t,got,want)
	})
}

func assertCorrectMessage(t testing.TB, got,want string){
	t.Helper()
	
	if got != want {
			t.Errorf("got %q, want %q",got,want)
	}
}

