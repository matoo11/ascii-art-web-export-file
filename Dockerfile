FROM golang:1.22

LABEL authors = "Ali Mahdi / Zahra Sayed Mohamed"
LABEL version = "1.0"
LABEL description = "Docker file to build and run the Ascii Art Generator"

# Set the working directory inside the container
WORKDIR /app

# Copy the Go application and related files to the working directory
COPY . .

# Build the Go application
RUN go build -o main .

# Expose the necessary port
EXPOSE 8080

# Run the compiled application
ENTRYPOINT [ "./main" ]


