const randomGroupIndex = Math.floor(Math.random() * 52)
sessionStorage.setItem("randomGroupIndex", randomGroupIndex)
sessionStorage.setItem("oneArtist", groupsNameArray[randomGroupIndex])
document.getElementById("groupName").textContent = groupsNameArray[randomGroupIndex]
document.getElementById("groupImage").innerHTML = groupsImageArray[randomGroupIndex]
document.getElementById("groupCreation").textContent = "Created in " + creationDatesArray[randomGroupIndex]
document.getElementById("groupAlbum").textContent = "First album : " + firstAlbumsArray[randomGroupIndex]
document.getElementById("groupMembers").textContent = "Members : " + groupsMembersArray[randomGroupIndex].join(", ")