package main

import (
	"encoding/json"
	"html/template"
	"net/http"
)

type ApiData struct {
	Artists	string	`json:"artists"`
	Locations	string	`json:"locations"`
	Dates	string	`json:"dates"`
	Relation	string	`json:"relation"`
}

type Data struct {
	Artists	[]Artist
	Locations	[]Location
	Dates	[]Date
	Relation	[]Relation
}

type Artist struct {
	ID	int	`json:"id"`
	Image	string	`json:"image"`
	Name	string	`json:"name"`
	Members	[]string	`json:"members"`
	CreationDate	int	`json:"creationDate"`
	FirstAlbum	string	`json:"firstAlbum"`
	Locations	string	`json:"locations"`
	ConcertDates	string	`json:"concertDates"`
	Relations	string	`json:"relations"`
}

type LocationWrapper struct {
	Index	[]Location	`json:"index"`
}

type Location struct {
	ID	int	`json:"id"`
	Locations	[]string	`json:"locations"`
	Dates	string	`json:"dates"`
}

type DateWrapper struct {
	Index	[]Date	`json:"index"`
}

type Date struct {
	ID	int	`json:"id"`
	Dates	[]string	`json:"dates"`
}

type RelationWrapper struct {
	Index	[]Relation	`json:"index"`
}

type Relation struct {
	ID	int	`json:"id"`
	DatesLocations	map[string][]string	`json:"datesLocations"`
}

type HomeData struct {
	Data	Data
	Title string
}

type SearchData struct {
	Data	Data
	Title string
}

type MemberData struct {
	Data	Data
	Title string
}

func main() {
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
	apiData, err := getApiData("https://groupietrackers.herokuapp.com/api")
	checkError(err)
	data := HomeData{
		Data: apiData,
		Title: "Groupie",
	}
	tmpl.Execute(w, data)
}

func handlerSearch(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("pages/search.html"))
	apiData, err := getApiData("https://groupietrackers.herokuapp.com/api")
	checkError(err)
	data := SearchData{
		Data: apiData,
		Title: "Groupie",
	}
	tmpl.Execute(w, data)
}

func handlerMember(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("pages/member.html"))
	apiData, err := getApiData("https://groupietrackers.herokuapp.com/api")
	checkError(err)
	data := MemberData{
		Data: apiData,
		Title: "Groupie",
	}
	tmpl.Execute(w, data)
}

func getApiData(apiPath string) (Data, error) {
	var data Data
	resp, err := http.Get(apiPath)
	checkError(err)
	defer resp.Body.Close()
	var api ApiData
	decoder := json.NewDecoder(resp.Body) // create the decoder
	err = decoder.Decode(&api) // use the decoder on api data
	checkError(err)
	respArtists, err := http.Get(api.Artists) // get artists
	checkError(err)
	defer respArtists.Body.Close()
	err = json.NewDecoder(respArtists.Body).Decode(&data.Artists) // read artists content
	checkError(err)
	respLocations, err := http.Get(api.Locations) // get locations
	checkError(err)
	var locationWrapper	LocationWrapper
	err = json.NewDecoder(respLocations.Body).Decode(&locationWrapper) // read locations content
	checkError(err)
	data.Locations = locationWrapper.Index
	defer respLocations.Body.Close()
	respDates, err := http.Get(api.Dates) // get dates
	checkError(err)
	var dateWrapper DateWrapper
	err = json.NewDecoder(respDates.Body).Decode(&dateWrapper) // read dates content
	checkError(err)
	data.Dates = dateWrapper.Index
	defer respDates.Body.Close()
	respRelation, err := http.Get(api.Relation) // get relation
	checkError(err)
	var relationWrapper RelationWrapper
	err = json.NewDecoder(respRelation.Body).Decode(&relationWrapper) // read relation content
	checkError(err)
	data.Relation = relationWrapper.Index
	defer respRelation.Body.Close()
	return data, nil
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}