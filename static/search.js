const resultTitle = document.getElementById('resultTitle')
const resultCard = document.getElementById('resultCard')
const search = sessionStorage.getItem('oneArtist')
if (search && search.trim() !== '') {
    resultTitle.style.display = 'block'
    const searchToLower = search.toLowerCase()
    const results = []
    for (let i = 0; i < groupsNameArray.length; i++) {
        const name = groupsNameArray[i].toLowerCase()
        if (name.includes(searchToLower)) {
            results.push({ id: groupsIdArray[i], name: groupsNameArray[i], image: groupsImageArray[i] })
        }
    }
    const resultsCards = document.getElementById('resultsCards')
    resultsCards.innerHTML = ""
    results.forEach(result => {resultsCards.innerHTML += `
        <div class="card" data-name="${result.name}">
            ${result.image} 
            <p>${result.name}</p>
        </div>
        `
    })
}
const randomGroupOne = Math.floor(Math.random() * 11)
sessionStorage.setItem("randomGroupOne", randomGroupOne)
const randomGroupTwo = Math.floor(Math.random() * (21 - 12 + 1)) + 12
sessionStorage.setItem("randomGroupTwo", randomGroupTwo)
const randomGroupThree = Math.floor(Math.random() * (31 - 22 + 1)) + 22
sessionStorage.setItem("randomGroupThree", randomGroupThree)
const randomGroupFour = Math.floor(Math.random() * (38 - 32 + 1)) + 32
sessionStorage.setItem("randomGroupFour", randomGroupFour)
const randomGroupFive = Math.floor(Math.random() * (45 - 39 + 1)) + 39
sessionStorage.setItem("randomGroupFive", randomGroupFive)
const randomGroupSix = Math.floor(Math.random() * (51 - 46 + 1)) + 46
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
document.querySelectorAll('.card').forEach(card => {
    card.addEventListener('click', () => {
        console.log("CLICK SUR CARD :", card);
        console.log("dataset.name =", card.dataset.name);
        console.log("dataset.id =", card.dataset.id);
        if (card.dataset.name) {
            sessionStorage.setItem('oneArtist', card.dataset.name)
        }
        if (card.dataset.id) {
            switch(card.dataset.id) {
                case "1":
                    sessionStorage.setItem('randomGroupIndex', randomGroupOne)
                    sessionStorage.setItem('oneArtist', groupsNameArray[randomGroupOne])
                    break;
                case "2":
                    sessionStorage.setItem('randomGroupIndex', randomGroupTwo)
                    sessionStorage.setItem('oneArtist', groupsNameArray[randomGroupTwo])
                    break;
                case "3":
                    sessionStorage.setItem('randomGroupIndex', randomGroupThree)
                    sessionStorage.setItem('oneArtist', groupsNameArray[randomGroupThree])
                    break;
                case "4":
                    sessionStorage.setItem('randomGroupIndex', randomGroupFour)
                    sessionStorage.setItem('oneArtist', groupsNameArray[randomGroupFour])
                    break;
                case "5":
                    sessionStorage.setItem('randomGroupIndex', randomGroupFive)
                    sessionStorage.setItem('oneArtist', groupsNameArray[randomGroupFive])
                    break;
                case "6":
                    sessionStorage.setItem('randomGroupIndex', randomGroupSix)
                    sessionStorage.setItem('oneArtist', groupsNameArray[randomGroupSix])
                    break;
            }
        }
        window.location.href = "/member"
    })
})