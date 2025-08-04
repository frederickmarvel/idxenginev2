include .env

deploy:
	docker-compose up -d
clean:
	rm -rf build/
	go clean .
protoc:
	protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative --experimental_allow_proto3_optional proto/*.proto
	protoc-go-inject-tag --input="proto/*.pb.go"
	#protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative --experimental_allow_proto3_optional */**/*.proto
	#protoc-go-inject-tag --input="*/**/*.pb.go"
injector:
	wire ./injector/**
prod:
	make build-linux
build:
	docker buildx build --platform linux/amd64 . -t hmdockerhub/pluto-v2-core:$(tag) --target builder --build-arg VERSION=$(tag) --build-arg GO_MOD_TAG=${GO_MOD_TAG} --build-arg GITLAB_USERNAME=${GITLAB_USERNAME} --build-arg GITLAB_PASSWORD=${GITLAB_PASSWORD}
push:
	docker push hmdockerhub/pluto-v2-core:$(tag)
get-module:
	go mod tidy
	# go get gitlab.com/dana-kripto-indonesia/earn-sdk/holybible@${GO_MOD_TAG}
	go get git.verzth.work/go/crypt@${GO_MOD_TAG}
	# go get gitlab.com/dana-kripto-indonesia/go-sdk/utils@${GO_MOD_TAG}
	# go get gitlab.com/dana-kripto-indonesia/earn-pool/integration/clog@${GO_MOD_TAG}
	# go get gitlab.com/dana-kripto-indonesia/earn-pool/proto/clog@${GO_MOD_TAG}
migrate:
	goose -dir=migration mysql "${DB_USER}:${DB_PASSWORD}@tcp(${DB_HOST})/${DB_NAME}" up
	goose -dir=migration mysql "${DB_USER}:${DB_PASSWORD}@tcp(${DB_HOST})/${DB_NAME}" status
migrate-local:
	build/goose -dir=src/schema/migrations mysql ${DATABASE_URL} up
	build/goose -dir=src/schema/migrations mysql ${DATABASE_URL} status
build-linux:
	# env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/rest engine/rest/rest.go
	# env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/insider engine/insider/insider.go
	# env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/nebula engine/nebula/nebula.go
	# env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/job engine/job/job.go
	env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/routine engine/routine/routine.go
	# env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/safety engine/safety/safety.go
	env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/goose engine/goose/goose.go
	# env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/seeder engine/seeder/seeder.go
	# env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/eco engine/eco/eco.go
build-mac:
	env GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o build/goose engine/goose/goose.go
	env GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o build/routine engine/routine/routine.go
build-rest:
	go build -o build/rest engine/rest/rest.go
build-rest-linux:
	env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/rest engine/rest/rest.go