# postgres-backup

Backup PostgreSQL databases to S3.

## Contents

- [Usage with Swarm and Cron Controller](#usage-with-swarm-and-cron-controller)
- [Usage with Swarm and crazy-max/swarm-cronjob](#usage-with-swarm-and-crazy-maxswarm-cronjob)
- [Build a branch image](#build-a-branch-image)

## Usage with Swarm and Cron Controller

[Cron Controller for Swarm](https://github.com/swarm-deploy/cron-controller)

Set the schedule on the Swarm service and start with zero replicas. Cron Controller
manages the replicas and records one artifact per successfully stored backup using
the rules built into the image (`db_name`, `object_key`, `size_bytes`).

The two `org.swarm-deploy.service.sync.policy.*` labels are only needed when
deploying through swarm-deploy. Remove the legacy `swarm.cronjob.*` labels when
migrating from crazy-max/swarm-cronjob.

```yaml
services:
  postgres-backup:
    image: artarts36/postgres-backup:latest
    secrets:
      - postgres18-backuper-s3-key-id
      - postgres18-backuper-s3-key-secret
      - postgres18-password
    environment:
      MAX_BACKUPS: 30

      STORAGE_S3_ENDPOINT: s3.cloud.ru
      STORAGE_S3_REGION: ru-central-1
      STORAGE_S3_ACCESS_KEY_FILE: /run/secrets/postgres18-backuper-s3-key-id
      STORAGE_S3_SECRET_KEY_FILE: /run/secrets/postgres18-backuper-s3-key-secret
      STORAGE_S3_BUCKET: postgres-backups
      STORAGE_S3_USE_SSL: 'true'

      PG_DATABASE: users,posts
      PG_USER: iuser
      PG_PASSWORD_FILE: /run/secrets/postgres18-password
      PG_HOST: postgres18
      PG_PORT: 5432
    networks:
      - infra
    deploy:
      mode: replicated
      replicas: 0
      labels:
        org.swarm-deploy.cron.schedule: "0 0 * * *"
        org.swarm-deploy.service.sync.policy.replicasManaged: "false"
        org.swarm-deploy.service.sync.policy.selfHeal: "false"
      restart_policy:
        condition: none
```

## Usage with Swarm and crazy-max/swarm-cronjob

[CronJob for Swarm](https://github.com/crazy-max/swarm-cronjob)

```yaml
services:
  postgres-backup:
    image: artarts36/postgres-backup:latest
    secrets:
      - postgres18-backuper-s3-key-id
      - postgres18-backuper-s3-key-secret
      - postgres18-password
    environment:
      MAX_BACKUPS: 30

      STORAGE_S3_ENDPOINT: s3.cloud.ru
      STORAGE_S3_REGION: ru-central-1
      STORAGE_S3_ACCESS_KEY_FILE: /run/secrets/postgres18-backuper-s3-key-id
      STORAGE_S3_SECRET_KEY_FILE: /run/secrets/postgres18-backuper-s3-key-secret
      STORAGE_S3_BUCKET: postgres-backups
      STORAGE_S3_USE_SSL: 'true'

      PG_DATABASE: users,posts
      PG_USER: iuser
      PG_PASSWORD_FILE: /run/secrets/postgres18-password
      PG_HOST: postgres18
      PG_PORT: 5432
    networks:
      - infra
    deploy:
      labels:
        - "swarm.cronjob.enable=true"
        - "swarm.cronjob.schedule=0 0 * * *"
        - "swarm.cronjob.skip-running=false"
      restart_policy:
        condition: none
```

The application exits with a non-zero code if any database backup or retention
cleanup fails. Successfully stored backups still produce artifacts even if
another database or a subsequent cleanup fails.

## Build a branch image

Run the **Build branch image** workflow manually and select a branch. It publishes
`artarts36/postgres-backup:branch-<branch-name>` (slashes become hyphens).
The tag is removed from Docker Hub when the branch is deleted.
