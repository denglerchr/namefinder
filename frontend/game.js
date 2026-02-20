// New global to track the name string for the modal
let currentNameString = ""; 

function showUserSelection(users) {
    showView("view-user-select");
    const list = document.getElementById("user-selection-list");
    list.innerHTML = "";
    
    totalUserCount = users.length;

    users.forEach(u => {
        const btn = document.createElement("button");
        btn.innerHTML = `<strong>${u.name}</strong> <span style='opacity:0.7; font-size:0.9em'>(Next: #${u.progress})</span>`;
        btn.className = "primary-btn";
        btn.style.marginBottom = "10px";
        btn.style.textAlign = "left";
        btn.onclick = () => startGame(u);
        list.appendChild(btn);
    });
}

async function startGame(user) {
    activeUser = user;
    const uRes = await fetch("/users");
    const uData = await uRes.json();
    totalNames = uData.max_id || 0;
    if(uData.users) totalUserCount = uData.users.length;

    if (activeUser.progress > totalNames) {
        showView("view-finished");
        return;
    }
    currentViewingId = activeUser.progress;
    showView("view-voting");
    document.getElementById("voting-user-display").innerHTML = `Voting as <strong>${activeUser.name}</strong>`;
    loadName(currentViewingId);
}

function reviewFromStart() {
    currentViewingId = 1;
    showView("view-voting");
    document.getElementById("voting-user-display").innerHTML = `Voting as <strong>${activeUser.name}</strong>`;
    loadName(currentViewingId);
}

function goToPreviousName() {
    if (currentViewingId > 1) {
        currentViewingId--;
        loadName(currentViewingId);
    }
}

async function loadName(id) {
    document.getElementById("progress-display").innerText = `${id} / ${totalNames}`;
    const backBtn = document.getElementById("btn-back");
    backBtn.style.display = (id > 1) ? "block" : "none";

    const area = document.getElementById("voting-area");
    area.innerHTML = "<h3>Loading...</h3>";
    
    try {
        const res = await fetch(`/name?id=${id}`);
        if (!res.ok) { area.innerHTML = "<h3>Error loading name.</h3>"; return; }
        const nameData = await res.json();

        // Capture name for the modal
        currentNameString = nameData.name; 

        // --- NEW GENDER COLOR LOGIC ---
        const g = nameData.gender || "";
        const hasM = g.includes('M');
        const hasF = g.includes('F');
        
        let nameColor = "var(--primary)"; // Default blue
        let genderLabel = "Boy";

        if (hasM && !hasF) {
            nameColor = "#3B82F6"; // Blue
            genderLabel = "Boy";
        } else if (hasF && !hasM) {
            nameColor = "#EC4899"; // Pink
            genderLabel = "Girl";
        } else {
            // Either both (M+F) or neither (?)
            nameColor = "#8B5CF6"; // Violet
            genderLabel = "Unisex";
        }

        area.innerHTML = `
            <div style="font-size: 2.5rem; font-weight: 800; color: ${nameColor}; margin-bottom: 5px; line-height: 1.2;">
                ${nameData.name}
            </div>
            <div style="color: var(--text-muted); font-size: 1.1em; margin-bottom: 25px; font-weight: 500;">
                ${genderLabel}
            </div>
            <div class="score-grid">
                <button class="score-btn" onclick="submitScore(${id}, 0)">0</button>
                <button class="score-btn" onclick="submitScore(${id}, 1)">1</button>
                <button class="score-btn" onclick="submitScore(${id}, 2)">2</button>
                <button class="score-btn" onclick="submitScore(${id}, 3)">3</button>
                <button class="score-btn" onclick="submitScore(${id}, 4)">4</button>
                <button class="score-btn best" onclick="submitScore(${id}, 5)">5</button>
            </div>
            <p style="margin-top:20px; font-size:0.8rem; color: #9ca3af;">Tip: Use keyboard numbers 0-5</p>
        `;
        window.onkeyup = (e) => {
            if (e.key >= '0' && e.key <= '5') submitScore(id, parseInt(e.key));
        };
    } catch (e) { console.error(e); }
}

async function submitScore(id, score) {
    window.onkeyup = null; 
    const area = document.getElementById("voting-area");
    area.innerHTML = "<h3 style='color:var(--primary)'>Saved!</h3>";

    const res = await fetch(`/score?id=${id}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ user: activeUser.name, score: score })
    });

    if (res.ok) {
        // --- PERFECT MATCH CHECK ---
        if (score === 5) {
            try {
                const sRes = await fetch(`/score?id=${id}`);
                const sData = await sRes.json();
                
                if (sData.scores && sData.scores.length === totalUserCount) {
                    const allFives = sData.scores.every(s => s.score === 5);
                    if (allFives) {
                        showMatchModal(currentNameString); // Pass the name
                        return; 
                    }
                }
            } catch(e) { console.error("Match check failed", e); }
        }

        proceedToNext();
    } else {
        alert("Error saving score");
        location.reload();
    }
}

function proceedToNext() {
    currentViewingId++;
    if (currentViewingId > totalNames) {
         showView("view-finished");
    } else {
         loadName(currentViewingId);
    }
}

// --- Match Modal Logic ---
function showMatchModal(name) {
    const modal = document.getElementById("match-overlay");
    
    // Inject the name into the modal text
    const displayEl = document.getElementById("match-name-display");
    if(displayEl) displayEl.innerText = name;

    modal.classList.remove("hidden");
    
    // Confetti logic
    for(let i=0; i<40; i++) {
        const conf = document.createElement("div");
        conf.className = "confetti";
        conf.style.left = Math.random() * 100 + "vw";
        conf.style.backgroundColor = ['#EF4444', '#10B981', '#3B82F6', '#F59E0B', '#8B5CF6'][Math.floor(Math.random()*5)];
        conf.style.animationDuration = (Math.random() * 2 + 1.5) + "s";
        modal.appendChild(conf);
    }
}

function closeMatchModal() {
    document.getElementById("match-overlay").classList.add("hidden");
    const confettis = document.querySelectorAll(".confetti");
    confettis.forEach(c => c.remove());
    proceedToNext();
}