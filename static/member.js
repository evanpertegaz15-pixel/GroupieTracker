let oneArtist = sessionStorage.getItem('oneArtist') || '' //gets the value stored in sessionStorage, else gets ''
let groupIndex = groupsNameArray.indexOf(oneArtist)
if (groupIndex === -1) {
    groupIndex = Number(sessionStorage.getItem('randomGroupIndex')) || -1
}
if (groupIndex !== -1) { // checks value and type
    document.getElementById("groupName").textContent = groupsNameArray[groupIndex]
    document.getElementById("groupImage").innerHTML = groupsImageArray[groupIndex]
    const membersList = document.getElementById("membersList")
    groupsMembersArray[groupIndex].forEach(member => {
        let listItem = document.createElement("li")
        listItem.textContent = member
        membersList.appendChild(listItem)
    })
    document.getElementById("creationDate").innerHTML = "<strong>Created in :</strong> " + creationDatesArray[groupIndex]
    document.getElementById("firstAlbum").innerHTML = "<strong>First album published</strong> the " + firstAlbumsArray[groupIndex] + " (DD/MM/YYYY)."
    const relation = relationArray[groupIndex]
    const relationCleaned = relation.replace(/^map\[/, "").replace(/\]$/, "") //removes 'map[' at the start and ']' at the end
    const relationSplitted = relationCleaned.split(" ") //creates a list with each relation
    let nextDates = ""
    relationSplitted.forEach(rel => {
        const parts = rel.split(":") //splits each relation into two parts: location and date(s)
        if (parts.length < 2) return
        const location = parts[0].replace(/_/g, " ").replace(/-/g, " ").split(" ").map(word => word.charAt(0).toUpperCase() + word.slice(1)).join(" ") //replaces underscores and dashes with spaces
        const dates = parts[1].replace("[", "").replace("]", "").split(" ").filter(Boolean).map(date => {
            const [day, month, year] = date.split("-")
            return `${day}/${month}/${year}` //formats date as DD/MM/YYYY
        }).join(", ")
        nextDates += `<li><strong>${location}</strong> - ${dates}</li>`
    })
    document.getElementById("relation").innerHTML = nextDates
}