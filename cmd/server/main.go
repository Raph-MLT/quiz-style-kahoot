// Démarrage du serveur uniquement : toute la logique est dans internal/.
package main

import (
	"crypto/rand"
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"quiz/internal/game"
	"quiz/internal/quizgen"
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

	// Création de quiz à partir d'un PDF : seulement si une clé API est fournie.
	var gen web.Generator
	if os.Getenv("ANTHROPIC_API_KEY") != "" {
		gen = web.Generator(quizgen.New(anthropic.NewClient()))
		log.Print("Création de quiz par PDF : activée")
	} else {
		log.Print("Création de quiz par PDF : désactivée (ANTHROPIC_API_KEY absente)")
	}

	log.Printf("Quiz : %d questions, écoute sur %s", len(questions), *addr)
	log.Fatal(http.ListenAndServe(*addr, web.NewWithGenerator(store.New(rand.Reader), questions, gen)))
}
