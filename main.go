package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var notes []Note
var nextID = 1
const notesFile = "notes.json"

func init() {
	loadNotes()
}

func loadNotes() {
	data, err := ioutil.ReadFile(notesFile)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Erro ao ler arquivo: %v\n", err)
		}
		return
	}

	err = json.Unmarshal(data, &notes)
	if err != nil {
		log.Printf("Erro ao decodificar JSON: %v\n", err)
		return
	}

	if len(notes) > 0 {
		nextID = notes[len(notes)-1].ID + 1
	}
}

func saveNotes() error {
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(notesFile, data, 0644)
}

func getNotes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
}

func createNote(w http.ResponseWriter, r *http.Request) {
	var note Note
	err := json.NewDecoder(r.Body).Decode(&note)
	if err != nil {
		http.Error(w, "Erro ao decodificar JSON", http.StatusBadRequest)
		return
	}

	note.ID = nextID
	note.CreatedAt = time.Now()
	note.UpdatedAt = time.Now()
	nextID++

	notes = append(notes, note)
	saveNotes()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(note)
}

func getNoteByID(w http.ResponseWriter, r *http.Request, id int) {
	for _, note := range notes {
		if note.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(note)
			return
		}
	}
	http.Error(w, "Nota não encontrada", http.StatusNotFound)
}

func updateNote(w http.ResponseWriter, r *http.Request, id int) {
	var updatedNote Note
	err := json.NewDecoder(r.Body).Decode(&updatedNote)
	if err != nil {
		http.Error(w, "Erro ao decodificar JSON", http.StatusBadRequest)
		return
	}

	for i, note := range notes {
		if note.ID == id {
			notes[i].Title = updatedNote.Title
			notes[i].Content = updatedNote.Content
			notes[i].UpdatedAt = time.Now()
			saveNotes()

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(notes[i])
			return
		}
	}
	http.Error(w, "Nota não encontrada", http.StatusNotFound)
}

func deleteNote(w http.ResponseWriter, r *http.Request, id int) {
	for i, note := range notes {
		if note.ID == id {
			notes = append(notes[:i], notes[i+1:]...)
			saveNotes()
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Nota não encontrada", http.StatusNotFound)
}

func handleNotes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	path := r.URL.Path
	if path == "/api/notes" {
		if r.Method == http.MethodGet {
			getNotes(w, r)
		} else if r.Method == http.MethodPost {
			createNote(w, r)
		} else {
			http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		}
	} else if len(path) > len("/api/notes/") {
		idStr := path[len("/api/notes/"):]
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}

		if r.Method == http.MethodGet {
			getNoteByID(w, r, id)
		} else if r.Method == http.MethodPut {
			updateNote(w, r, id)
		} else if r.Method == http.MethodDelete {
			deleteNote(w, r, id)
		} else {
			http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		}
	} else {
		http.Error(w, "Rota não encontrada", http.StatusNotFound)
	}
}

func main() {
	http.HandleFunc("/api/notes", handleNotes)
	http.HandleFunc("/api/notes/", handleNotes)

	port := ":9000"
	fmt.Printf("🚀 Servidor iniciado em http://localhost%s\n", port)
	fmt.Println("Endpoints disponíveis:")
	fmt.Println("  GET    /api/notes       - Listar todas as notas")
	fmt.Println("  POST   /api/notes       - Criar nova nota")
	fmt.Println("  GET    /api/notes/{id}  - Obter nota por ID")
	fmt.Println("  PUT    /api/notes/{id}  - Atualizar nota")
	fmt.Println("  DELETE /api/notes/{id}  - Deletar nota")

	log.Fatal(http.ListenAndServe(port, nil))
}
