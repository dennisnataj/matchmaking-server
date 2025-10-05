package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Player struct { //Defines a player type with one field ID
	ID string `json:"id"`
}

var (
	queue     []Player                  // waiting players
	matches   = make(map[string]string) // playerID -> opponentID
	queueLock sync.Mutex
)

// Handle /join request
func joinHandler(w http.ResponseWriter, r *http.Request) {
	var p Player
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}

	queueLock.Lock()
	defer queueLock.Unlock()

	//Add player to queue
	queue = append(queue, p)
	fmt.Println("Player joined:", p.ID)

	//If at least 2 players waiting, create a match
	if len(queue) >= 2 {
		p1 := queue[0]
		p2 := queue[1]
		queue = queue[2:]

		matches[p1.ID] = p2.ID
		matches[p2.ID] = p1.ID
		fmt.Println("Matched:", p1.ID, "vs", p2.ID)
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("joined queue"))
}

// Handle /match request
func matchHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	queueLock.Lock()
	defer queueLock.Unlock()

	if opponent, ok := matches[id]; ok {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"opponent": opponent,
		})

	} else {
		w.Write([]byte("waiting"))
	}

}

func main() {
	http.HandleFunc("/join", joinHandler)
	http.HandleFunc("/match", matchHandler)

	fmt.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
