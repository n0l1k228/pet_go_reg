FROM golang:1.25

WORKDIR /coffee

COPY . .

RUN go mod tidy
RUN go build -o /coffee/exe main.go

CMD ["/coffee/exe"] 