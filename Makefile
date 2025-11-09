APP_NAME=gitops-app
IMAGE_NAME=gitops-explore:latest

.PHONY: build docker-build

build:
    go build -v -o $(APP_NAME) ./apps

docker-build:
    # For Minikube local build: run `eval $(minikube -p minikube docker-env)` first.
    docker build -t $(IMAGE_NAME) .