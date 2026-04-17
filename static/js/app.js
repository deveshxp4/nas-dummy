// Delete file with confirmation
function deleteFile(filename) {
    if (!confirm('Are you sure you want to delete ' + filename + '?')) {
        return;
    }

    fetch('/delete/' + encodeURIComponent(filename), {
        method: 'DELETE'
    })
    .then(response => {
        if (response.ok) {
            location.reload();
        } else {
            alert('Failed to delete file');
        }
    })
    .catch(error => {
        alert('Error: ' + error);
    });
}
