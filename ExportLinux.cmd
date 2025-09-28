if exist relive del /Q relive
go get -u
go mod tidy
set GOOS=linux
set GOARCH=amd64
go build -trimpath -o relive