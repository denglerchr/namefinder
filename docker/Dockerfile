# To build:
# Download the firstnames.csv file and its license file from https://github.com/KarlAmort/firstname-database
# and place them in the root folder.
# From the root folder, run:
# `docker build -f docker/Dockerfile -t namefinder-app .`

# To run the application, use:
# `docker run -d -p 8080:8080 -v ${PWD}/data:/data --name my-namefinder namefinder-app`


# ==========================================
# Stage 1: Build the Go binary
# ==========================================
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o namefinder .

# ==========================================
# Stage 2: Create the minimal production image
# ==========================================
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

# 1. Put the binary and CSV in /app
WORKDIR /app
COPY --from=builder /app/namefinder .
COPY firstnames.csv .

# 2. Create a separate directory for the database
RUN mkdir /data

# 3. Switch the runtime working directory to /data. 
# Because the app runs from here, it will automatically create "names.db" in /data!
WORKDIR /data

EXPOSE 8080

# 4. Use the full path to run the app, and use --namefile to point back to the CSV in /app
ENTRYPOINT ["/app/namefinder", "--namefile", "/app/firstnames.csv"]