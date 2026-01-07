const resultTitle = document.getElementById('resultTitle')
const resultCard = document.getElementById('resultCard')
const search = sessionStorage.getItem('oneArtist')
if (search && search.trim() !== '') {
    resultTitle.style.display = 'block'
    resultCard.style.display = 'block'
    const index = groupsNameArray.findIndex(name => name.toLowerCase().includes(search.toLowerCase()))
    if (index !== -1) {
        document.getElementById('resultImage').innerHTML = groupsImageArray[index]
        document.getElementById('resultName').textContent = groupsNameArray[index]
    }
}
const randomGroupOne = Math.floor(Math.random() * 11)
sessionStorage.setItem("randomGroupOne", randomGroupOne)
const randomGroupTwo = Math.floor(Math.random() * (21 - 11 + 1)) + 11
sessionStorage.setItem("randomGroupTwo", randomGroupTwo)
const randomGroupThree = Math.floor(Math.random() * (31 - 21 + 1)) + 21
sessionStorage.setItem("randomGroupThree", randomGroupThree)
const randomGroupFour = Math.floor(Math.random() * (38 - 31 + 1)) + 31
sessionStorage.setItem("randomGroupFour", randomGroupFour)
const randomGroupFive = Math.floor(Math.random() * (45 - 38 + 1)) + 38
sessionStorage.setItem("randomGroupFive", randomGroupFive)
const randomGroupSix = Math.floor(Math.random() * (51 - 45 + 1)) + 45
sessionStorage.setItem("randomGroupSix", randomGroupSix)
document.getElementById("groupImageOne").innerHTML = groupsImageArray[randomGroupOne]
document.getElementById("groupNameOne").textContent = groupsNameArray[randomGroupOne]
document.getElementById("groupImageTwo").innerHTML = groupsImageArray[randomGroupTwo]
document.getElementById("groupNameTwo").textContent = groupsNameArray[randomGroupTwo]
document.getElementById("groupImageThree").innerHTML = groupsImageArray[randomGroupThree]
document.getElementById("groupNameThree").textContent = groupsNameArray[randomGroupThree]
document.getElementById("groupImageFour").innerHTML = groupsImageArray[randomGroupFour]
document.getElementById("groupNameFour").textContent = groupsNameArray[randomGroupFour]
document.getElementById("groupImageFive").innerHTML = groupsImageArray[randomGroupFive]
document.getElementById("groupNameFive").textContent = groupsNameArray[randomGroupFive]
document.getElementById("groupImageSix").innerHTML = groupsImageArray[randomGroupSix]
document.getElementById("groupNameSix").textContent = groupsNameArray[randomGroupSix]