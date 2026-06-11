build-Handler:
	GOOS=linux GOARCH=amd64 go build -o bootstrap main.go
	cp bootstrap ${ARTIFACTS_DIR}
build:
	GOOS=linux GOARCH=amd64 go build -o bootstrap main.go
deploy:
	sam build
	sam deploy --guided