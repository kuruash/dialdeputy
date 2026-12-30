# DialDeputy gateway operations

Use this guide to check the deployed Go gateway, release a change from GitHub, or restore a working deployment. Run terminal commands from the repository root.

## Check the live gateway

```bash
curl -i --max-time 90 https://dialdeputy-gateway.onrender.com/health/ready
```

Expect HTTP **200**, a JSON content type, and the following body.

```json
{"status":"ready"}
```

A 404 at `/` is expected. Use `/health/ready` for monitoring. A successful response confirms the gateway can serve HTTP requests. To identify the version serving traffic, check the live commit in Render.

A free Render instance can take about a minute to wake after 15 minutes of inactivity. If the first request times out, inspect **Logs** for startup messages and try once more.

## Run locally

Use the Go version specified in `go.mod`. Start the gateway with either command below. Stop it with Ctrl+C before switching methods.

**Go**

```bash
PORT=8080 go run ./cmd/gateway
```

**Docker**

```bash
docker build -t dialdeputy-gateway:local .
docker run --rm -e PORT=8080 -p 127.0.0.1:8080:8080 dialdeputy-gateway:local
```

In another terminal, check the response.

```bash
curl -i http://127.0.0.1:8080/health/ready
```

If port 8080 is busy, change the Docker mapping to `127.0.0.1:9091:8080` and use port 9091 in curl. The gateway still listens on 8080 inside the container.

## Check changes before opening a pull request

Run each command and resolve failures before merging. Formatting should list no files. The race detector needs a supported Go environment with cgo enabled.

```bash
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
go build ./...
docker build -t dialdeputy-gateway:local .
```

## Release from GitHub

The intended release path is a pull request into `main`, followed by CI on the merged commit and automatic deployment through Render. Check the actual settings before relying on either safeguard.

| Where to look | Expected configuration |
| --- | --- |
| GitHub → Actions → CI | The workflow in `.github/workflows/ci.yml` runs on PRs targeting `main` and pushes to `main`. |
| GitHub → Settings → Branches | The active rule for `main` requires a PR and the `verify` job. Confirm the rule applies to administrators if everyone must follow it. |
| Render → dialdeputy-gateway → Settings | Linked repository `kuruash/dialdeputy`, branch `main`, Docker runtime, root `Dockerfile`. |
| Render → Auto-Deploy | **After CI Checks Pass** |
| Render → Health Check Path | `/health/ready` |

1. On the PR, open **CI / verify**. Check the result for the latest commit. A queued run has no verdict. If a job fails, inspect the first failed step and fix the branch.
2. Merge after all required checks and reviews pass. In GitHub Actions, open the **push** run for the new commit on `main`. Record its commit ID.
3. In Render → **Deploys**, wait for an automatic deployment of that same commit. Compare the source commit with the one from step 2. The PR branch commit can differ after a merge.
4. Confirm **Live** and repeat the public readiness check. If the old commit still serves traffic, a 200 response alone cannot confirm the release.

### Verify the safeguards

- **Merge protection.** On a test branch, deliberately change only the readiness test expectation from 200 to 201. Confirm `TestReady` fails for that reason in Actions and that the PR explicitly reports a required check blocking the merge. Never merge the failing change.
- **Recovery.** Restore the original test and keep a useful documentation change in the PR. Confirm the tests pass and follow the release steps above without triggering a manual deploy.
- **Deployment policy.** A failed PR never reaching `main` tests merge protection only. To check the deployment policy, inspect Auto-Deploy and compare the successful main run with Render's deployment event. Do not deliberately break `main`.

## Configuration

The readiness endpoint requires no API keys. Set `PORT` in the process environment locally. Render supplies it automatically, normally as `10000`. The gateway must listen on all interfaces inside the container.

Keep local values in an ignored `.env` file. Go does not load that file automatically. Use placeholders in `.env.example`. Add required deployment values through Render → **Environment**. Never paste secret values into logs, PRs, or troubleshooting screenshots.

## Diagnose a failed release

| Symptom | First action |
| --- | --- |
| CI stays queued | Open the job and read the runner message. Check [GitHub Status](https://www.githubstatus.com/) for delays. If service is healthy, inspect the workflow's runner labels and concurrency settings. |
| CI fails but merging is available | Check the active branch rule, exact required job name, and administrator bypass settings. Leave the PR unmerged. |
| No automatic deployment | Check the linked branch and Auto-Deploy setting. Verify checks ran on the merged commit. Render waits if checks fail or no checks are detected. |
| Docker build fails | Open the failed deploy's build log. Reproduce with the local Docker build command at the same commit. |
| Service fails to start | Open Render → **Logs**. Compare the listening address and port with the service environment. Check for startup errors and loopback-only binding. |
| Health check fails | Confirm the configured path, request it directly, and match the request time to the service logs. |

When reporting an incident, include the time and time zone, commit ID, workflow run link, deploy event, HTTP status, and first relevant redacted error.

## Manual deploy and rollback

**Retry a known-good commit.** Verify the latest commit on `main` passed CI and is the one you intend to release. Open Render → **Deploys → Manual Deploy → Deploy latest commit**. Confirm the deployed commit and public readiness response. A manual release cannot verify automatic deployment.

**Recover from a bad release.**

1. In **Deploys**, find the last known-good successful deployment and record its commit ID. Select **Rollback → Rollback to this deploy** if available.
2. Confirm the new deployment is live and repeat the readiness check. Review configuration separately because rollback does not restore every setting.
3. Correct or revert the faulty change through a PR. A Render rollback leaves Git history unchanged.
4. After the fix passes CI, check **Settings → Auto-Deploy** and restore **After CI Checks Pass** if disabled. Verify the corrected commit goes live. If necessary, deploy the verified fix manually.

## References

[Render deployments](https://render.com/docs/deploys) · [Health checks](https://render.com/docs/health-checks) · [Free instance behavior](https://render.com/docs/free) · [Rollbacks](https://render.com/docs/rollbacks) · [GitHub required checks](https://docs.github.com/en/pull-requests/how-tos/merge-and-close-pull-requests/troubleshooting-required-status-checks)
