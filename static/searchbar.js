const searchForm = document.querySelector('.bar'); //gets the element with class 'bar', the form
const searchbar = document.getElementById('searchbar');
if (searchForm) {
    searchForm.addEventListener('submit', function() {
        const oneArtist = searchbar.value; //gets the searchbar's value
        sessionStorage.setItem('oneArtist', oneArtist); //stores the searchbar's value in sessionStorage
    });
}