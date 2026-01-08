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
    const datesList = document.getElementById("relation")
    relationArray[groupIndex].forEach(date => {
        let listItem = document.createElement("li")
        listItem.textContent = date
        datesList.appendChild(listItem)
    })
}