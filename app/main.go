
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Note struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

var notes = []Note{
	{ID: 1, Title: "Welcome to Scribble", Content: "Your ideas start here. Write something amazing!"},
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/notes", notesHandler)

	fmt.Println("Scribble API is running at http://localhost:80")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Scribble API</title>
<style>
* { box-sizing: border-box; }
body {
    margin: 0;
    font-family: Arial, sans-serif;
    background: #f6f5f2;
    color: #252525;
}
header {
    padding: 22px 8%;
    background: white;
    border-bottom: 1px solid #e8e6e1;
    display: flex;
    justify-content: space-between;
}
.logo { font-size: 23px; font-weight: bold; }
.logo span { color: #9276d8; }
main {
    max-width: 1050px;
    margin: 65px auto;
    padding: 0 25px;
}
h1 { font-size: 38px; margin-bottom: 8px; }
.subtitle { color: #888; margin-bottom: 35px; }
.editor {
    background: white;
    border: 1px solid #e8e6e1;
    border-radius: 14px;
    padding: 30px;
    box-shadow: 0 8px 30px #00000008;
}
input, textarea {
    width: 100%;
    border: none;
    outline: none;
    font-family: inherit;
    background: transparent;
}
input { font-size: 25px; font-weight: bold; margin-bottom: 20px; }
textarea {
    font-size: 16px;
    line-height: 1.8;
    min-height: 280px;
    resize: vertical;
}
button {
    background: #9276d8;
    color: white;
    border: none;
    padding: 12px 22px;
    border-radius: 8px;
    cursor: pointer;
    font-size: 14px;
}
button:hover { background: #795bc0; }
#notes { margin-top: 30px; }
.note {
    background: white;
    border-radius: 10px;
    padding: 18px;
    margin-bottom: 12px;
    border: 1px solid #eee;
    cursor: pointer;
}
.note h3 { margin: 0 0 8px; }
.note p { color: #888; margin: 0; }
footer { text-align: center; color: #aaa; padding: 30px; }
</style>
</head>
<body>
<header>
<div class="logo">scribble<span>.</span></div>
<div>YOUR PERSONAL SPACE</div>
</header>
<main>
<h1>Your thoughts, your space.</h1>
<p class="subtitle">A little space to capture whatever is on your mind.</p>
<div class="editor">
<input id="title" placeholder="Give your note a title...">
<textarea id="content" placeholder="Start writing something..."></textarea>
<button onclick="saveNote()">Save note</button>
<button onclick="newNote()" style="background:#eee;color:#333;margin-left:8px">New note</button>
</div>
<div id="notes"></div>
</main>
<footer>Made for your thoughts. Scribble API © 2026</footer>
<script>
let notes = [];
let editing = null;

async function loadNotes() {
    const response = await fetch('/api/notes');
    notes = await response.json();
    renderNotes();
}

async function saveNote() {
    const title = document.getElementById('title').value;
    const content = document.getElementById('content').value;
    if (!title.trim() && !content.trim()) return alert('Write something first!');
    await fetch('/api/notes', {
        method: 'POST',
        headers: {'Content-Type':'application/json'},
        body: JSON.stringify({id: editing, title, content})
    });
    newNote();
    loadNotes();
}

function newNote() {
    editing = null;
    document.getElementById('title').value = '';
    document.getElementById('content').value = '';
}

function editNote(id) {
    const note = notes.find(n => n.id === id);
    if (!note) return;
    editing = id;
    document.getElementById('title').value = note.title;
    document.getElementById('content').value = note.content;
}

function renderNotes() {
    document.getElementById('notes').innerHTML = '<h2>Your notes</h2>' +
    notes.map(n => '<div class="note" onclick="editNote(' + n.id + ')"><h3>' +
    escapeHTML(n.title || 'Untitled') + '</h3><p>' +
    escapeHTML(n.content.slice(0,100)) + '</p></div>').join('');
}

function escapeHTML(value) {
    return String(value).replace(/[&<>"']/g, c => ({
        '&':'&amp;', '<':'&lt;', '>':'&gt;',
        '"':'&quot;', "'":'&#39;'
    })[c]);
}

loadNotes();
</script>
</body>
</html>`)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func notesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(notes)

	case http.MethodPost:
		var incoming Note
		if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if incoming.ID != 0 {
			for i := range notes {
				if notes[i].ID == incoming.ID {
					notes[i].Title = incoming.Title
					notes[i].Content = incoming.Content
					json.NewEncoder(w).Encode(notes[i])
					return
				}
			}
		}

		incoming.ID = len(notes) + 1
		notes = append(notes, incoming)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(incoming)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
