<!-- SPDX-License-Identifier: MIT -->
# Release records: what each deploy shipped

`reviewer release` lists the merged pull requests a deploy shipped, each with its risk labels,
whether a person reviewed it, and what has happened to it since. Unreviewed pull requests come
first: when a release goes wrong, they are where to look. It writes nothing to GitHub.

```
reviewer release --from v1.3.0 --to v1.4.0          # a batched release between two tags
reviewer release --from 1a2b3c4 --to 5d6e7f8        # an automated deploy of one merge
reviewer release --deployment 8178124636            # what one GitHub deployment shipped
reviewer release --from v1.3.0 --to v1.4.0 --format csv
```

- **The range** is the commits the second ref has and the first does not, read page by page, so a
  release of more than 250 commits is listed in full. If the second ref is behind the first, the
  deploy was a rollback: the listing names what it takes out, newest first, and says so.
- **Each commit's pull requests** come from GitHub: a squash merge's one commit, or every commit a
  merge commit brought in. A pull request GitHub names that never merged is left out. A commit no
  pull request introduced, such as a push straight to the branch, is listed by its hash.
- **Risk labels** are the ones in the hidden list of this tool's own risk comment, as `reviewer
  outcomes` reads them. Set `github.selfLogin` if the token cannot say who it is.
- **Outcomes** are `reviewer outcomes`' labels, measured from the earliest merge in the range to
  now. A pull request merged less than 14 days ago is marked "window open": a later change to its
  lines may still come.
- **`--deployment ID`** lists the range from the commit of the last successful deployment to the
  same environment before it to the deployment's own commit. The first deployment to an
  environment has no range; use `--from` and `--to`.

## Recording deploys

`--deployment` reads GitHub's deployment records. How a deploy gets one depends on how it runs.

### A GitHub Actions job that names an `environment:`

Nothing to add. GitHub creates the deployment for the job's commit and environment, and marks it
in progress and then successful or failed as the job runs.

### A GitHub Actions job that does not

Add the deploy-record step before and after the deploy. The job needs `deployments: write`.

```yaml
jobs:
  deploy:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      deployments: write
    steps:
      - id: record
        uses: adamtait/reviewer/deploy-record@<commit SHA>
        with:
          environment: production
          state: start
      - run: ./deploy.sh
      - if: always()
        uses: adamtait/reviewer/deploy-record@<commit SHA>
        with:
          environment: production
          state: ${{ job.status == 'success' && 'success' || 'failure' }}
          deployment-id: ${{ steps.record.outputs.deployment-id }}
```

Pin the action by commit SHA, as every action that holds a token should be.

### A deploy tool outside GitHub Actions

Make the same two calls from the tool, with a token that has deployments write on the
repository:

```sh
# Before the deploy: create the deployment for the commit being deployed.
id=$(curl -fsS -X POST -H "Authorization: Bearer $TOKEN" -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/OWNER/REPO/deployments" \
  -d "{\"ref\":\"$SHA\",\"environment\":\"production\",\"auto_merge\":false,\"required_contexts\":[],\"task\":\"deploy\"}" \
  | jq -r .id)

# After it: success or failure.
curl -fsS -X POST -H "Authorization: Bearer $TOKEN" -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/OWNER/REPO/deployments/$id/statuses" -d '{"state":"success"}'
```

`auto_merge` off, because recording a deploy must never merge anything, and `required_contexts`
empty, because the deploy has happened whatever GitHub thinks of the commit's checks.

## Incidents

An incident is an open issue with the `incident` label. Under the data flywheel design, while one
is open no merge class in the repository merges without review, and the trip job records it
against what shipped. There are two ways to file one, and they make the same record.

**By hand**, with the issue form [`examples/incident.yml`](../examples/incident.yml): copy it to
`.github/ISSUE_TEMPLATE/incident.yml`. It sets the label and asks for the environment, the suspected
deployment, release or commit, and when it started.

**From another tool**, such as an incident tool's automation or a deploy pipeline, with
`reviewer incident`:

```sh
reviewer incident open --repo OWNER/REPO --source pagerduty --id Q1W2E3 \
  --environment production --started 2026-11-30T14:05:00Z --shipped v1.4.0 \
  --title "Checkout errors" --note "5xx on /checkout"
reviewer incident resolve --repo OWNER/REPO --source pagerduty --id Q1W2E3
```

- `--source` and `--id` name the tool and its own ID for the incident. They key the issue, so a
  webhook delivered twice opens one issue, and `resolve` closes the issue that ID opened, with a
  comment. A resolve with nothing open does nothing.
- It needs a token with Issues write on the repository, in `GITHUB_TOKEN`, and nothing more.
- Unlike the rest of this tool, it exits 1 when it could not write the record, because the
  caller is automation that has to know.
- GitHub's issue lists lag a change by a few seconds. `open` and `resolve` wait for them (up to
  about 20 seconds) so that an open followed quickly by a resolve, or two opens at once, still
  end with one issue, closed.

Run it wherever the incident tool can run a command or a small script: its own automation step, a
CI job the tool triggers, or a function a team already runs. This tool runs no service to receive
webhooks itself (the design's AF-25).

Anyone with write access can open or close an incident issue. Opening one only stops merges;
closing one early lifts stage 2's stop, but not a pause the trip job has opened, which only a
reviewed policy change resumes. No merge decision reads a deployment record.
