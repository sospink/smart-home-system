.PHONY: dev-up dev-down dev-restart dev-status dev-logs remote-minio-deploy remote-minio-status remote-minio-logs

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

remote-minio-deploy:
	./scripts/deploy-minio-remote.sh

remote-minio-status:
	./scripts/remote-minio-status.sh

remote-minio-logs:
	./scripts/remote-minio-logs.sh
