// Démarrage du serveur uniquement : toute la logique est dans internal/.
package main

import (
	"crypto/rand"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"quiz/internal/game"
	"quiz/internal/history"
	"quiz/internal/quizgen"
	"quiz/internal/store"
	"quiz/internal/web"
)

func main() {
	addr := flag.String("addr", ":8080", "adresse d'écoute")
	path := flag.String("questions", "questions.json", "fichier de questions par défaut")
	dataDir := flag.String("data", "data", "dossier de l'historique (un fichier JSON par animateur)")
	chrono := flag.Duration("chrono", 20*time.Second, "durée d'une question (0 : pas de chrono)")
	maxPDF := flag.Int("max-pdf", 10, "générations de quiz par PDF autorisées par heure (0 : illimité)")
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

	hist, err := history.New(*dataDir, game.RealClock{})
	if err != nil {
		log.Fatal(err)
	}

	var opts []game.Option
	if *chrono > 0 {
		opts = append(opts, game.WithTimer(game.RealClock{}, *chrono))
	}
	games := store.New(rand.Reader, opts...)
	go func() { // nettoyage : les parties sans activité depuis 6 h sont oubliées
		for range time.Tick(10 * time.Minute) {
			if n := games.Prune(6 * time.Hour); n > 0 {
				log.Printf("nettoyage : %d partie(s) inactive(s) supprimée(s)", n)
			}
		}
	}()

	// Création de quiz à partir d'un PDF : seulement si une clé API est fournie.
	var gen web.Generator
	if os.Getenv("ANTHROPIC_API_KEY") != "" {
		gen = web.Generator(quizgen.New(anthropic.NewClient()))
		log.Printf("Création de quiz par PDF : activée (%d par heure au plus)", *maxPDF)
	} else {
		log.Print("Création de quiz par PDF : désactivée (ANTHROPIC_API_KEY absente)")
	}

	log.Printf("Quiz : %d questions par défaut, chrono %v, historique dans %s/, écoute sur %s", len(questions), *chrono, *dataDir, *addr)
	log.Fatal(http.ListenAndServe(*addr, web.NewServer(web.Config{
		Store: games, Questions: questions, Generator: gen, History: hist, MaxGenerationsPerHour: *maxPDF,
	})))
}
