IMG_REPO   ?= ghcr.io/$(shell gh api user --jq .login 2>/dev/null || echo sandeep4545)
NS         ?= crawlers

demo: check-minikube build-images kustomize-apply open-grafana

check-minikube:
	@minikube status >/dev/null 2>&1 || (echo "start minikube first" && exit 1)

build-images:
	@eval $$(minikube docker-env); \
	docker build -t $(IMG_REPO)/synthetic-crawler:latest -f synthetic-crawler/Dockerfile synthetic-crawler; \
	docker build -t $(IMG_REPO)/otel-ebpf-probe:latest   -f otel-ebpf-probe/Dockerfile   otel-ebpf-probe;

kustomize-apply:
	kubectl apply -k kustomize/overlays/dev

open-grafana:
	@echo "Port-forward Grafana 3000 ..."
	@kubectl -n observability port-forward svc/grafana 3000:3000 2>/dev/null &
	@sleep 3 && xdg-open http://localhost:3000/d/proxy-usage 2>/dev/null || true
