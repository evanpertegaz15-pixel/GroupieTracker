//let groupsArray = []
//let creationDatesArray = []
//let firstAlbumsArray = []
let oneArtist = "Queen"
let groupIndex = groupsArray.indexOf(oneArtist)

if (groupIndex !== -1) { // checks value and type
    document.getElementById("groupName").textContent = "The group's name is " + groupsArray[groupIndex] + "."
    document.getElementById("creationDate").textContent = "It's been created in " + creationDatesArray[groupIndex] + "."
    document.getElementById("firstAlbum").textContent = "Their first album was published the " + firstAlbumsArray[groupIndex] + " (DD/MM/YYYY)."
}