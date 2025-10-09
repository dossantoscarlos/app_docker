# Git Flow Configuration

When finishing a feature branch using git flow, use only the name of the feature after the `/`.

For example, if the branch is `feature/my-feature`, you should run:

```bash
git flow feature finish my-feature
```

# Branching Strategy

For any changes, a new branch should be created using `git flow`.

-   For new features, use `git flow feature start <feature-name>`.
-   For bug fixes, use `git flow bugfix start <bugfix-name>`.

If `git flow` is not installed, you must request its installation.

# Pull Requests

After finishing a branch with `git flow`, you must create a pull request using the GitHub CLI (`gh`).

If `gh` is not installed, you must request its installation.