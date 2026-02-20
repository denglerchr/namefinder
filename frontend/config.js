function initUserSetup() {
    showView("view-config-users");
    document.getElementById("user-inputs").innerHTML = ""; 
    addUserInput(false);
    addUserInput(false);
}

function addUserInput(removable = true) {
    const div = document.createElement("div");
    div.className = "user-row";
    div.innerHTML = `
        <input type="text" placeholder="User Name" class="config-user-name">
        ${removable ? `<button class="danger-btn" onclick="this.parentElement.remove()">✕</button>` : ''}
    `;
    document.getElementById("user-inputs").appendChild(div);
}

async function goToConfigCountries() {
    const inputs = document.querySelectorAll(".config-user-name");
    const users = Array.from(inputs).map(i => i.value.trim()).filter(n => n !== "");
    if (users.length < 2 || (new Set(users).size !== users.length)) {
        alert("Please enter at least 2 unique users.");
        return;
    }
    configData.users = users;

    const res = await fetch("/configuration/countries");
    const data = await res.json();

    const list = document.getElementById("country-list");
    list.innerHTML = "";
    data.countries.forEach(c => {
        const label = document.createElement("label");
        label.innerHTML = `<input type="checkbox" value="${c}"> ${c}`;
        list.appendChild(label);
    });
    showView("view-config-filters");
}

function toggleSelectAll(btn) {
    const checkboxes = document.querySelectorAll('#country-list input[type="checkbox"]');
    const isSelectAll = btn.innerText === "Select All";
    checkboxes.forEach(cb => cb.checked = isSelectAll);
    btn.innerText = isSelectAll ? "Deselect All" : "Select All";
}

async function submitConfiguration() {
    configData.genders = Array.from(document.querySelectorAll('input[name="gender"]:checked')).map(el => el.value);
    configData.countries = Array.from(document.querySelectorAll('#country-list input:checked')).map(el => el.value);
    if (configData.countries.length === 0) { alert("Select at least one country."); return; }

    const res = await fetch("/configuration", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(configData)
    });
    if (res.ok) location.reload();
    else alert("Error saving configuration.");
}