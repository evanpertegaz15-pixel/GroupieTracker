package main

import (
	"encoding/json"
	"html/template"
	"net/http"
)

// Links to sub-APIs
type ApiData struct {
	Artists   string `json:"artists"`
	Locations string `json:"locations"`
	Dates     string `json:"dates"`
	Relation  string `json:"relation"`
}

// Main data of the API
type Data struct {
	Artists   []Artist
	Locations []Location
	Dates     []Date
	Relation  []Relation
}

// Data from artists
type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

// Wrapper of locations' index
type LocationWrapper struct {
	Index []Location `json:"index"`
}

// Data from locations
type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

// Wrapper of dates' index
type DateWrapper struct {
	Index []Date `json:"index"`
}

// Data from dates
type Date struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

// Wrapper of relation's index
type RelationWrapper struct {
	Index []Relation `json:"index"`
}

// Data from relation
type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// Data for home.html
type HomeData struct {
	Data  Data
	Title string
}

// Data for search.html
type SearchData struct {
	Data  Data
	Title string
}

// Data for member.html
type MemberData struct {
	Data  Data
	Title string
}

/*
* Launches the server.
 */
func main() {
	http.HandleFunc("/", handlerHome)
	http.HandleFunc("/search", handlerSearch)
	http.HandleFunc("/member", handlerMember)
	http.Handle("/pages/", http.StripPrefix("/pages/", http.FileServer(http.Dir("pages"))))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static")))) // get local directory "static"
	http.Handle("/img/", http.StripPrefix("/img/", http.FileServer(http.Dir("img"))))          // get local directory "img"
	http.ListenAndServe(":8080", nil)                                                          // start server on port 8080
}

/*
* Generates home page.
* w : http.ResponseWriter = the page writer
* r : *http.Request = the page requester
 */
func handlerHome(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("pages/home.html"))
	apiData, err := getApiData("https://groupietrackers.herokuapp.com/api")
	checkError(err)
	data := HomeData{
		Data:  apiData,
		Title: "GroupieNebula",
	}
	tmpl.Execute(w, data)
}

/*
* Generates search page.
* w : http.ResponseWriter = the page writer
* r : *http.Request = the page requester
 */
func handlerSearch(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("pages/search.html"))
	apiData, err := getApiData("https://groupietrackers.herokuapp.com/api")
	checkError(err)
	data := SearchData{
		Data:  apiData,
		Title: "GroupieNebula",
	}
	tmpl.Execute(w, data)
}

/*
* Generates member page.
* w : http.ResponseWriter = the page writer
* r : *http.Request = the page requester
 */
func handlerMember(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("pages/member.html"))
	apiData, err := getApiData("https://groupietrackers.herokuapp.com/api")
	checkError(err)
	data := MemberData{
		Data:  apiData,
		Title: "GroupieNebula",
	}
	tmpl.Execute(w, data)
}

/*
* Gathers all the API's data.
* apiPath : string = path / link to the API
* return = Data, the API data ; error, an error if it occurs
 */
func getApiData(apiPath string) (Data, error) {
	var data Data
	resp, err := http.Get(apiPath)
	checkError(err)
	defer resp.Body.Close()
	var api ApiData
	decoder := json.NewDecoder(resp.Body) // create the decoder
	err = decoder.Decode(&api)            // use the decoder on api data
	checkError(err)
	respArtists, err := http.Get(api.Artists) // get artists
	checkError(err)
	defer respArtists.Body.Close()
	err = json.NewDecoder(respArtists.Body).Decode(&data.Artists) // read artists content
	checkError(err)
	respLocations, err := http.Get(api.Locations) // get locations
	checkError(err)
	var locationWrapper LocationWrapper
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

/*
* Checks if an error has occured.
* err : error = the error to check
 */
func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
