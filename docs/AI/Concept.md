# Name decision application

The application is a web application with the backend written in Golang and frontend written in plain html and javascript. The application is configured on first startup and once configured, a person can chose its user to vote on names.

## Configuration

To start the program, one will just run the program with a required keyword argument for the path of a csv file that contains the names, and some optional flags. E.g., 
```sh
namefinder --port 8080 --namefile firstnames.csv
```

An example for entries in the CSV file is given below.
```text
name;gender;Great Britain;Ireland;U.S.A.;Italy;Malta;Portugal;Spain;France;Belgium;Luxembourg;the Netherlands;East Frisia;Germany;Austria;Swiss;Iceland;Denmark;Norway;Sweden;Finland;Estonia;Latvia;Lithuania;Poland;Czech Republic;Slovakia;Hungary;Romania;Bulgaria;Bosnia and Herzegovina;Croatia;Kosovo;Macedonia;Montenegro;Serbia;Slovenia;Albania;Greece;Russia;Belarus;Moldova;Ukraine;Armenia;Azerbaijan;Georgia;Kazakhstan/Uzbekistan,etc.;Turkey;Arabia/Persia;Israel;China;India/Sri Lanka;Japan;Korea;Vietnam;other countries
Aad;M;;;;;;;;;;;-5;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
Aadam;M;;;;;;;;;;;;;;;;;;;;;-8;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
Aadje;F;;;;;;;;;;;-8;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
...
```
with the numbers indicating the amount of occurances in the specified country (2^x % where x is the number in the country column).

The user can then select visit the web application which will start in configuration mode, unless an SQLite database is already present. The application first allows selecting the amount of users and set their names (duplicates not allowed, at least 2 users required). Upon clicking next, the user will configure which names make it into the list, by selecting one or mutliple countries from the column names in the CSV file, served via the following endpoint:

**GET /configuration/countries**

```json
{
    "countries":["Great Britain", "Ireland", "U.S.A.", "Italy", "Malta", "Portugal", "Spain", "France", ...]
}
```

All column names from the CSV except "name" and "gender" are assumed to be country names. The user can also select on this page whether the application should only include male or female names, or both. Upon clicking next, the frontend sends a request to the backend with all selected settings, e.g.,

**POST /configuration**

```json
{
    "users":["Christian", "Jeanne"],
    "countries":["Ireland", "Iceland"],
    "genders":["m", "f"]
}
```

The backend will then:
1) filter the CSV file for the names of the specified gender(s) and a value of >T (where T can be set via the flag --threshold, default -6) in the country's column.
2) create an SQLite file containing the users, the names (shuffles) and the users progress and name scores.

## Main application

From now on, a name file is not required anymore, and upon starting the application, a user will first either select to see the highest scored names or select its user from the list

**GET /users**

```json
{
    "users":[{"name":"Christian", "progress":14}, {"name":"Jeanne", "progress":1}]
}
```

and will then be presented with a name where he left of last time. 

**GET /name?id=14**
```json
{
    "name":"Aadam"
}
```

He can then rank the name with a score between 0 to 5 (5 is best) via either clicking on a button or typing in the number on his keyboard. The score is transmitted to the backend

**POST /score?id=14**

```json
{
    "user":"Christian",
    "score":2
}
```

Should the user reach the last id (e.g., request an id higher than the max ID), the user is presented with a page showing "You scored all names" and a button to view the scores. 

## Scores
The score page shows the names in a scrollable list, sorted from highest to lowest score. The score is just the sum of all individual scores from all users. A name only appears in the list, once all users have scored it. Endpoint:

**GET /results**
```json
{"results":[{"id":9,"name":"Adelheid","total_score":11},{"id":6,"name":"Aatto","total_score":10},...]}
```

In addition, a user can click on a name in the list to get the details on the score for that name

**GET /score?id=9**

```json
{
    "scores":[
        {
            "user":"Christian",
            "score":2
        },
        {
            "user":"Jeanne",
            "score":4
        },
        ...
    ]
}
```