# GSC Public/Private Publication Status

Audit date: 2026-12-15
Repository: aminumudassir2-droid/global-scholar-chain

## Verified repository facts

- The repository is public.
- The default branch is `main`.
- At the time of this review, `main` had no branch protection enabled.
- The default-branch tree was a small website entry point, while the public branch `foundation/phase-1-starter` contained the broader application and Cosmos SDK/CometBFT chain source tree.
- Several additional `gsc/*` development branches are also public. A branch in a public repository is not private merely because it is not the default branch.
- The repository metadata did not report a selected license.
- The hybrid policy pull request is a draft and has not been merged.

## Consequence for the hybrid plan

The source code already present in public branches must be treated as publicly disclosed. Adding a copyright notice now does not make previously published source confidential and does not revoke copies, forks, caches, or downloads.

Do not try to conceal consensus-critical source code if independent validators and users need it to verify the network. Keep future proprietary product logic, private operations tooling, unreleased commercial integrations, and confidential materials in a separate private repository. Keep signing keys and credentials outside Git entirely.

## Security scan limitations

This review inspected repository metadata, branch trees, selected documentation, ignore files, and a limited set of secret-like search terms. The GitHub code-search check was performed against the default branch and is not a complete historical or all-branches secret scan. No conclusion that the entire repository is secret-free can be made from this limited check.

Before launch, scan every reachable branch and the full Git history with a dedicated secret scanner. If any credential is found or suspected, revoke/rotate it immediately; deleting it from the current tree is not enough.

## Required owner actions

1. Review and merge the hybrid policy pull request only after inspecting its diff.
2. Enable branch protection or a ruleset for `main`: block force pushes and deletion; require pull requests; require at least one approval where feasible; require relevant CI checks once configured.
3. Enable secret scanning and push protection in repository Security settings where available.
4. Create a separate private repository for proprietary application/admin components. Do not move consensus rules or validator-verification logic there.
5. Review every public branch for secrets and proprietary material; do not assume the default branch is the only published code.
6. Review third-party dependencies, generated code, fonts, images, and other assets for license compatibility.
7. Obtain jurisdiction-specific legal advice before relying on copyright, contributor agreements, or trademark claims.

## Important distinction

A public repository without an explicit license is generally subject to default copyright rules, but public GitHub visibility still permits viewing and forking under GitHub's platform terms. This is not equivalent to a private repository and does not prevent someone from independently implementing similar ideas.
