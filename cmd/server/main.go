// Démarrage du serveur uniquement : toute la logique est dans internal/.
package main

import (
	"crypto/rand"
	"flag"
	"log"
	"net/http"
	"os"

	"quiz/internal/game"
	"quiz/internal/store"
	"quiz/internal/web"
)

func main() {
	addr := flag.String("addr", ":8080", "adresse d'écoute")
	path := flag.String("questions", "questions.json", "fichier de questions")
	flag.Parse()

	f, err := os.Open(*path)
	if err != nil {
		log.Fatal(err)
	}
	questions, err := game.LoadQuestions(f)
	f.Close()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Quiz : %d questions, écoute sur %s", len(questions), *addr)
	log.Fatal(http.ListenAndServe(*addr, web.New(store.New(rand.Reader), questions)))
}
