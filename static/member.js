let oneArtist = sessionStorage.getItem('oneArtist') || '' //gets the value stored in sessionStorage, else gets ''
let groupIndex = groupsNameArray.indexOf(oneArtist)
if (groupIndex === -1) {
    groupIndex = Number(sessionStorage.getItem('randomGroupIndex')) || -1
}
if (groupIndex !== -1) { // checks value and type
    document.getElementById("groupName").textContent = "The group's name is " + groupsNameArray[groupIndex] + "."
    document.getElementById("groupImage").innerHTML = groupsImageArray[groupIndex]
    document.getElementById("groupMembers").textContent = "Their members are : " + groupsMembersArray[groupIndex] + "."
    document.getElementById("creationDate").textContent = "It's been created in " + creationDatesArray[groupIndex] + "."
    document.getElementById("firstAlbum").textContent = "Their first album was published the " + firstAlbumsArray[groupIndex] + " (DD/MM/YYYY)."
    document.getElementById("relation").textContent = "They will play in : " + relationArray[groupIndex] + "."
}