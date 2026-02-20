document.addEventListener("DOMContentLoaded", async () => {
    try {
        const res = await fetch("/users");
        const data = await res.json();

        if (data.users && data.users.length > 0) {
            showUserSelection(data.users);
        } else {
            initUserSetup();
        }
    } catch (e) {
        console.error("Failed to init", e);
        document.body.innerHTML = "<h1 style='text-align:center; margin-top:50px;'>Backend unavailable</h1>";
    }
});