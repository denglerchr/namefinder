// Global State
let configData = { users: [], countries: [], genders: [] };
let activeUser = null;
let totalNames = 0;
let currentViewingId = 0;
let totalUserCount = 0; // We will need this to check if "All users" voted 5

// --- HELPER FUNCTIONS ---

function showView(viewId) {
    document.querySelectorAll(".container > div").forEach(el => {
        // Don't hide the overlay modals
        if (!el.classList.contains("modal-overlay") && !el.classList.contains("header-logo")) {
            el.classList.add("hidden");
        }
    });
    document.getElementById(viewId).classList.remove("hidden");
}

function closeModal(event) {
    if (!event || event.target.id === "modal-overlay") {
        document.getElementById("modal-overlay").classList.add("hidden");
    }
}