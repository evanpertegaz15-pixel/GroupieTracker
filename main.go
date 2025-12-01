package main

import (
	"html/template"
	"net/http"
)

type HomeData struct {
	Title string
}

type SearchData struct {
	Title string
}

type MemberData struct {
	Title string
	GroupName	string
	Members	[]string
	CreationDate	int
	FirstAlbum	string
}

func main() {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	http.HandleFunc("/", handlerHome)
	http.HandleFunc("/search", handlerSearch)
	http.HandleFunc("/member", handlerMember)
	http.Handle("/pages/", http.StripPrefix("/pages/", http.FileServer(http.Dir("pages"))))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static")))) // get local directory "static"
	http.Handle("/img/", http.StripPrefix("/img/", http.FileServer(http.Dir("img"))))          // get local directory "img"
	http.ListenAndServe(":8080", nil)                                                          // start server on port 8080
}

func handlerHome(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("pages/home.html"))
	data := HomeData{
		Title: "Groupie",
	}
	tmpl.Execute(w, data)
}

func handlerSearch(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("pages/search.html"))
	data := SearchData{
		Title: "Groupie",
	}
	tmpl.Execute(w, data)
}

func handlerMember(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("pages/member.html"))
	data := MemberData{
		Title: "Groupie",
		GroupName: "Queen",
		Members: []string{"Freddie"},
		CreationDate: 1900,
		FirstAlbum: "11/02/1903",
	}
	tmpl.Execute(w, data)
}