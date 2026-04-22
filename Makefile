.PHONY: dev-up dev-down dev-restart dev-status dev-logs sync-amis-sdk remote-minio-deploy remote-minio-status remote-minio-logs deploy-cloud

dev-up:
	./scripts/dev-up.sh

dev-down:
	./scripts/dev-down.sh

dev-restart:
	./scripts/dev-restart.sh

dev-status:
	./scripts/dev-status.sh

dev-logs:
	./scripts/dev-logs.sh

sync-amis-sdk:
	./scripts/sync-amis-sdk.sh

remote-minio-deploy:
	./scripts/deploy-minio-remote.sh

remote-minio-status:
	./scripts/remote-minio-status.sh

remote-minio-logs:
	./scripts/remote-minio-logs.sh

deploy-cloud:
	./scripts/deploy-cloud.sh
