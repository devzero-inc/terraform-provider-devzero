default: fmt lint generate install

build:
	go build -v ./...

install: build
	go install -v ./...

lint:
	golangci-lint run

generate:
	cd tools; go generate ./...
	@echo "Patching workload_rule docs: removing internal-only fields..."
	@if [ "$$(uname)" = "Darwin" ]; then \
		sed -i '' '/`cooldown_minutes`/d' docs/resources/workload_rule.md; \
		sed -i '' '/`startup_period_seconds`/d' docs/resources/workload_rule.md; \
		sed -i '' '/`oom_cooldown_seconds`/d' docs/resources/workload_rule.md; \
		sed -i '' '/`scale_down_cooldown_seconds`/d' docs/resources/workload_rule.md; \
		sed -i '' '/`oom_max_reactions`/d' docs/resources/workload_rule.md; \
	else \
		sed -i '/`cooldown_minutes`/d' docs/resources/workload_rule.md; \
		sed -i '/`startup_period_seconds`/d' docs/resources/workload_rule.md; \
		sed -i '/`oom_cooldown_seconds`/d' docs/resources/workload_rule.md; \
		sed -i '/`scale_down_cooldown_seconds`/d' docs/resources/workload_rule.md; \
		sed -i '/`oom_max_reactions`/d' docs/resources/workload_rule.md; \
	fi
	@echo "Patch complete."

fmt:
	gofmt -s -w -e .

test:
	go test -v -cover -timeout=120s -parallel=10 ./...

testacc:
	TF_ACC=1 go test -v -cover -timeout 120m ./...

# files to be copied
SERVICES_DIR ?= ../services

# source dir for the generated proto bits, and connect RPC bits
SOURCE_PROTO_DIR = dakr/proto/api/v1
SOURCE_GEN_PB_DIR = dakr/gen/api/v1
SOURCE_GEN_CONNECT_DIR = dakr/gen/api/v1/apiv1connect

# target dir for the generated proto bits, and connect RPC bits
TARGET_PROTO_DIR = internal/proto/api/v1
TARGET_GEN_PB_DIR = internal/gen/api/v1
TARGET_GEN_CONNECT_DIR = internal/gen/api/v1/apiv1connect

PROTO_FILES       = common.proto instance.proto k8s.proto recommendation.proto cluster.proto user.proto team.proto trigger_authentication.proto profiling.proto container_health.proto container_events.proto cost_insights.proto cost_collection.proto
GEN_PB_FILES      = common.pb.go instance.pb.go k8s.pb.go recommendation.pb.go cluster.pb.go cluster_grpc.pb.go user.pb.go team.pb.go trigger_authentication.pb.go profiling.pb.go container_health.pb.go container_events.pb.go cost_insights.pb.go cost_collection.pb.go
GEN_CONNECT_FILES = k8s.connect.go recommendation.connect.go cluster.connect.go team.connect.go


.PHONY: proto
proto:
	@echo "Copying protos from $(SERVICES_DIR)/$(SOURCE_PROTO_DIR) to $(TARGET_PROTO_DIR)"
	@for proto in $(PROTO_FILES); do \
		if [ -f $(SERVICES_DIR)/$(SOURCE_PROTO_DIR)/$$proto ]; then \
			cp $(SERVICES_DIR)/$(SOURCE_PROTO_DIR)/$$proto $(TARGET_PROTO_DIR)/; \
		else \
			echo "Error: Missing file: $$proto"; \
			exit 1; \
		fi; \
	done
	@echo "Done copying protos."

	@echo "Copying generated pb.go files from $(SERVICES_DIR)/$(SOURCE_GEN_PB_DIR) to $(TARGET_GEN_PB_DIR)"
	@for proto in $(GEN_PB_FILES); do \
		if [ -f $(SERVICES_DIR)/$(SOURCE_GEN_PB_DIR)/$$proto ]; then \
			cp $(SERVICES_DIR)/$(SOURCE_GEN_PB_DIR)/$$proto $(TARGET_GEN_PB_DIR)/; \
		else \
			echo "Error: Missing file: $$proto"; \
			exit 1; \
		fi; \
	done
	@echo "Done copying generated pb.go files."
	
	@echo "Copying generated pb.go files for connect rpc from $(SERVICES_DIR)/$(SOURCE_GEN_CONNECT_DIR) to $(TARGET_GEN_CONNECT_DIR)"
	@for proto in $(GEN_CONNECT_FILES); do \
		if [ -f $(SERVICES_DIR)/$(SOURCE_GEN_CONNECT_DIR)/$$proto ]; then \
			cp $(SERVICES_DIR)/$(SOURCE_GEN_CONNECT_DIR)/$$proto $(TARGET_GEN_CONNECT_DIR)/; \
		else \
			echo "Error: Missing file: $$proto"; \
			exit 1; \
		fi; \
	done
	@echo "Done copying generated pb.go files."

	@echo "Replacing import paths in copied .go files..."
	@OLD_IMPORT="github.com/devzero-inc/services/dakr/gen/api/v1"; \
	NEW_IMPORT="github.com/devzero-inc/terraform-provider-devzero/internal/gen/api/v1"; \
	for f in $(TARGET_GEN_PB_DIR)/*.go $(TARGET_GEN_CONNECT_DIR)/*.go; do \
		if [ "$$(uname)" = "Darwin" ]; then \
			sed -i '' "s|$$OLD_IMPORT|$$NEW_IMPORT|g" $$f; \
		else \
			sed -i "s|$$OLD_IMPORT|$$NEW_IMPORT|g" $$f; \
		fi; \
	done
	@echo "Import path replacement complete."

.PHONY: fmt lint test testacc build install generate

