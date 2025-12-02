package main

import (
	"encoding/json"
	"html/template"
	"io/ioutil"
	"net/http"
)

type ApiData struct {
	Artists	string	`json:"artists"`
	Locations	string	`json:"locations"`
	Dates	string	`json:"dates"`
	Relation	string	`json:"relation"`
}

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
	checkError(err)
	defer resp.Body.Close()
	var api ApiData
	decoder := json.NewDecoder(resp.Body)
	err := decoder.Decode(&api)
	checkError(err)
	respArtists, err := http.Get(api.Artists)
	checkError(err)
	bodyArtists, err := ioutil.ReadAll(respArtists.Body)
	checkError(err)
	defer respArtists.Body.Close()
	respLocations, err := http.Get(api.Locations)
	checkError(err)
	bodyLocations, err := ioutil.ReadAll(respLocations.Body)
	checkError(err)
	defer respLocations.Body.Close()
	respDates, err := http.Get(api.Dates)
	checkError(err)
	bodyDates, err := ioutil.ReadAll(respDates.Body)
	checkError(err)
	defer respDates.Body.Close()
	respRelation, err := http.Get(api.Relation)
	checkError(err)
	bodyRelation, err := ioutil.ReadAll(respRelation.Body)
	checkError(err)
	defer respRelation.Body.Close()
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

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}