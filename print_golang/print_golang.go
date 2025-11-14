package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func main (){
	Print(os.Stdout,"Golang")
	log.Fatal(http.ListenAndServe(":5001",http.HandlerFunc(NetworkPrint)))
}

func Print(w io.Writer, text string) {
	 fmt.Fprintf(w,"Using %s",text)
}

func NetworkPrint(w http.ResponseWriter,r *http.Request){
	Print(w,"Golang Here")
}

