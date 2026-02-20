async function showResults() {
    showView("view-results");
    const container = document.getElementById("results-area");
    container.innerHTML = "Loading...";

    const res = await fetch("/results");
    const data = await res.json();

    if (!data.results || data.results.length === 0) {
        container.innerHTML = "<p>No names have been fully voted on yet.</p>";
        return;
    }

    const allResults = data.results;
    
    // Helper function to generate HTML rows
    const generateRows = (items) => {
        return items.map((r, i) => `
            <tr onclick="openDetailModal(${r.id}, '${r.name}')">
                <td class="rank-col">${i+1}</td>
                <td>${r.name}</td>
                <td class="score-col">${r.total_score}</td>
            </tr>
        `).join("");
    };

    // Initially show only Top 20
    const initialView = allResults.slice(0, 20);

    let html = `
        <table class="results-table">
            <thead>
                <tr>
                    <th class="rank-col">#</th>
                    <th>Name</th>
                    <th class="score-col">Total</th>
                </tr>
            </thead>
            <tbody id="results-tbody">
                ${generateRows(initialView)}
            </tbody>
        </table>
    `;

    // If there are more than 20 results, add the "Show All" button
    if (allResults.length > 20) {
        html += `
            <div style="text-align: center; margin-top: 15px;">
                <button id="btn-show-all" class="secondary-btn" style="width: auto; padding: 10px 30px;">
                    Show All (${allResults.length} names)
                </button>
            </div>
        `;
    }

    container.innerHTML = html;

    // Add Click Listener to the new button
    const btn = document.getElementById("btn-show-all");
    if (btn) {
        btn.onclick = () => {
            const tbody = document.getElementById("results-tbody");
            // Render the full list
            tbody.innerHTML = generateRows(allResults);
            // Remove the button after clicking
            btn.parentElement.remove();
        };
    }
}

async function openDetailModal(id, name) {
    const modal = document.getElementById("modal-overlay");
    const title = document.getElementById("modal-title");
    const body = document.getElementById("modal-body");

    title.innerText = name;
    body.innerHTML = "Fetching scores...";
    modal.classList.remove("hidden");

    try {
        const res = await fetch(`/score?id=${id}`);
        const data = await res.json();

        if (data.scores) {
            let html = "";
            data.scores.forEach(s => {
                html += `
                    <div class="detail-row">
                        <span>${s.user}</span>
                        <span style="font-weight:bold; color:var(--primary)">${s.score}</span>
                    </div>
                `;
            });
            body.innerHTML = html;
        } else {
            body.innerHTML = "No details available.";
        }
    } catch(e) {
        body.innerHTML = "Error loading details.";
    }
}