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

[`examples/incident.yml`](../examples/incident.yml) is an issue form with a fixed `incident`
label and fields for the environment, the suspected deployment, release or commit, and when it
started. Copy it to `.github/ISSUE_TEMPLATE/incident.yml`. Under the data flywheel design, an
open issue with that label stops every merge class in the repository from merging without review,
so a team whose incidents live in another tool has to open one here too, by hand or from that
tool, for that stop to apply.

Anyone with write access can create a deployment record or an incident issue. Release listings
and labels accept that; no merge decision reads a deployment record.
