# API Documentation

## 1. Configuration

These endpoints are used during the initial setup phase to populate the database.

### `GET /configuration/countries`

Retrieves the list of available countries detected in the CSV file header.

* **Method:** `GET`
* **Response:** `200 OK`
```json
{
  "countries": [
    "Great Britain",
    "Ireland",
    "U.S.A.",
    "France",
    ...
  ]
}

```



### `POST /configuration`

Initializes the game. It filters the CSV file based on the selected criteria, shuffles the names, and populates the SQLite database with users and the filtered name list.

* **Method:** `POST`
* **Content-Type:** `application/json`
* **Request Body:**
```json
{
  "users": ["Alice", "Bob"],
  "countries": ["Ireland", "USA"],
  "genders": ["M", "F"] 
}

```


*Note: `genders` matches if the CSV column contains the letter (e.g., "M" matches "M" and "M+F").*
* **Response:** `200 OK`
```json
{ "status": "ok" }

```



---

## 2. Game Logic

These endpoints handle the core gameplay loop: identifying users, fetching names, and submitting votes.

### `GET /users`

Retrieves the list of registered users and their current progress (the ID of the next name they need to vote on). Also returns the maximum name ID to help the frontend determine if the game is over.

* **Method:** `GET`
* **Response:** `200 OK`
```json
{
  "users": [
    { "name": "Alice", "progress": 12 },
    { "name": "Bob", "progress": 10 }
  ],
  "max_id": 350
}

```



### `GET /name`

Fetches the details of a specific name by its ID.

* **Method:** `GET`
* **Query Parameters:**
* `id` (int): The unique ID of the name.


* **Response:** `200 OK`
```json
{
  "id": 12,
  "name": "Aadam",
  "gender": "M"
}

```


* **Errors:** `404 Not Found` if the ID does not exist.

### `POST /score`

Submits a user's score for a specific name. If the user has already voted on this name, the score is updated (overwritten).

* **Method:** `POST`
* **Query Parameters:**
* `id` (int): The unique ID of the name being voted on.


* **Content-Type:** `application/json`
* **Request Body:**
```json
{
  "user": "Alice",
  "score": 5
}

```


*Note: Score must be an integer between 0 and 5.*
* **Response:** `200 OK`
```json
{ "status": "ok" }

```



---

## 3. Results & Details

These endpoints are used for the scoreboard and validation logic (e.g., "Perfect Match").

### `GET /score`

Retrieves the individual voting breakdown for a specific name.

* **Method:** `GET`
* **Query Parameters:**
* `id` (int): The unique ID of the name.


* **Response:** `200 OK`
```json
{
  "scores": [
    { "user": "Alice", "score": 5 },
    { "user": "Bob", "score": 4 }
  ]
}

```



### `GET /results`

Retrieves the leaderboard. Names are sorted by `total_score` (descending). A name is only included in this list if **all** configured users have voted on it.

* **Method:** `GET`
* **Response:** `200 OK`
```json
{
  "results": [
    {
      "id": 45,
      "name": "Liam",
      "total_score": 10
    },
    {
      "id": 12,
      "name": "Noah",
      "total_score": 9
    }
  ]
}

```