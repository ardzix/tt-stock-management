#!/usr/bin/env bash
set -euo pipefail

image=$1
commit=$2
service=tt-stock-management
runtime_env=/root/client/tt/tt-stock-management/.env
ca=arna-pg-vps-ca-20261215
ca_target=/run/secrets/arna_pg_vps_ca
relay='pg-prod.arnatech.internal:172.18.0.1'
required=(
    'DB_HOST=pg-prod.arnatech.internal'
    'DB_PORT=15432'
    'DB_DATABASE=stock_management_db'
    'DB_USERNAME=arna_stock_runtime'
    'PGSSLMODE=verify-full'
    "PGSSLROOTCERT=$ca_target"
)

test -s "$runtime_env"
for setting in "${required[@]}"; do
    test "$(grep "^${setting%%=*}=" "$runtime_env")" = "$setting"
done
test "$(grep -c '^DB_PASSWORD=' "$runtime_env")" = 1
grep -Eq '^DB_PASSWORD=.+$' "$runtime_env"
docker config inspect "$ca" >/dev/null

if docker service inspect "$service" >/dev/null 2>&1; then
    settings=$(docker service inspect "$service" --format '{{range .Spec.TaskTemplate.ContainerSpec.Env}}{{println .}}{{end}}' |
        grep -E '^(DB_(HOST|PORT|DATABASE|USERNAME)|PGSSLMODE|PGSSLROOTCERT)=')
    for setting in "${required[@]}"; do
        test "$(grep "^${setting%%=*}=" <<< "$settings")" = "$setting"
    done
    docker service inspect "$service" --format '{{range .Spec.TaskTemplate.ContainerSpec.Hosts}}{{println .}}{{end}}' |
        grep -Fxq '172.18.0.1 pg-prod.arnatech.internal'
    mounted_ca=$(docker service inspect "$service" --format '{{range .Spec.TaskTemplate.ContainerSpec.Configs}}{{if eq .File.Name "/run/secrets/arna_pg_vps_ca"}}{{println .ConfigName}}{{end}}{{end}}')
    test "$mounted_ca" = "$ca"
    existing=true
else
    existing=false
fi

docker pull "$image"
test "$(docker image inspect "$image" --format '{{index .Config.Labels "org.opencontainers.image.revision"}}')" = "$commit"
digest=$(docker image inspect "$image" --format '{{range .RepoDigests}}{{println .}}{{end}}' |
    grep -E '^ardzix/tt-stock-management@sha256:[0-9a-f]{64}$')
[[ "$digest" =~ ^ardzix/tt-stock-management@sha256:[0-9a-f]{64}$ ]]

if "$existing"; then
    docker service update --with-registry-auth --update-failure-action rollback --image "$digest" "$service"
else
    docker service create --name "$service" --replicas 1 --network production \
        --env-file "$runtime_env" --host "$relay" --config "source=$ca,target=$ca_target,mode=0444" \
        --restart-condition on-failure --restart-delay 5s --restart-max-attempts 3 --restart-window 120s \
        --with-registry-auth "$digest"
fi
