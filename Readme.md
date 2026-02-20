# Name Finder

<img src="docs/screenshots/Voting.png" alt="Name Finder App Screenshot" width="400">

**Name Finder** is a vibe-coded web application designed to help future parents (or groups) find the perfect name. It is based on a name list from https://github.com/KarlAmort/firstname-database and can be self hosted easily. Each person rates names individually. The app tracks your progress, identifies matches, and compiles a leaderboard of your favorite choices.

You are first asked to configure the application by providing names for all people participating in the votes (e.g., just the two future parents), by selecting the genders to include and by selecting countries of names that you want to include.

Afterwards each player can start voting. 

Screenshots can be found in the [docs/screenshots](docs/screenshots) folder.)

## 🚀 Getting Started

### Prerequisites

* A computer/laptop to host the application in your network.

### Installation & Running

You can download the application for your platform under the [releases](https://github.com/denglerchr/namefinder/releases) page.
You can then simply extract and run the binary (double-click on Windows). The name file is included in the package.

For advanced users: you can of course build the application yourself or build a docker image.

**Optional Flags:**
* `--port`: Change the web server port (default: 8080).
* `--threshold`: Set the popularity cut-off (default: -6). Higher numbers mean stricter filtering.
* `--namefile`: Manually point to the name file in CSV format

**Access the App**
Once running, the application will print the URLs to access it.
* **On the host computer:** Visit `http://localhost:8080`
* **On mobile devices:** Use the "Network" URL displayed in the terminal (e.g., `http://192.168.1.5:8080`). *Note: Your phone must be on the same Wi-Fi as the computer.*

## 📖 How to Use

### Phase 1: Configuration

1. Open the app in your browser.
2. **Add Users:** Enter the names of the people voting (e.g., "Mom", "Dad").
3. **Select Filters:**
* Choose the Gender (Boy, Girl, or Both).
* Select the Countries you want to source names from.

4. Click **"Start Game"**. This will generate the list of names and shuffle them.

### Phase 2: Voting

1. Select your user profile.
2. You will be presented with one name at a time.
3. Rate the name from **0** (Hate it) to **5** (Love it).
* *Tip:* You can use keyboard keys `0`-`5` for faster voting.
* *Mistake?* Use the **Back** button to change your previous score.


4. If everyone gives a name a **5**, a "Perfect Match" celebration will appear on your screen!

### Phase 3: The Decision

1. Once you finish the list (or earlier), click **"View Final Scoreboard"**.
2. The list is sorted by total score.
3. Click on any name in the list to see the detailed breakdown of who voted what.

## 📂 Data Format (CSV)

The application expects a semicolon-delimited CSV file. The columns should be:
`name`, `gender`, followed by a list of countries. The values under countries represent popularity.

**Example:**

```csv
name;gender;Great Britain;Ireland;U.S.A.;France;Germany
Liam;M;-2;-1;-1;-5;-3
Emma;F;-2;-2;-1;-2;-2
...
```

* `name`: The name string.
* `gender`: `M` (Male) or `F` (Female). entries like `M+F` are supported.
* `Country Columns`: Integer values. Higher values = more popular.

## 🛠️ Technical Details

* **Backend:** Go (Golang) standard library + `modernc.org/sqlite`.
* **Frontend:** Plain HTML/CSS/JavaScript (No framework required).
* **Database:** SQLite (`names.db` is created automatically in the folder).
* **Deployment:** The frontend is embedded into the Go binary, making it a single executable file.

## ⚠️ Important Note

Do not close the terminal window while playing! The application stops running if the window is closed. To save your progress, simply stop the server; the database saves automatically after every vote. If you need to reset the configuration, you can just remove the database and restart the application.