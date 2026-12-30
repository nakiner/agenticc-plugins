# GitHub review

Shows the review comments of a pull request at their lines, and sends your answers back.

Open a clone of a repository at github.com on the branch of an open pull request. In Changes press "Read from GitHub": the
button "Branch" appears, with the commits of the branch and the comments under their lines. Reply answers in the thread, as
you. In a terminal `/github-review refresh` lists the comments with their ids, and `/github-review reply <id> <text>` answers one.
With several pull requests for one branch, `/github-review refresh <number>` chooses. Comments that were read once are read
again when Changes is opened after a pause.

**Access.** The quick way is an access token of your own: Settings, Plugins, Plugin settings, "Access token", or
`agenticc plugin secret github-review token`. A fine-grained token needs "Pull requests: Read and write" for the repository (GitHub
adds "Metadata: Read"); a classic one the scope `repo`, or `public_repo` for public repositories only.

**Signing in** needs an app, which is **not registered yet**: `client_id` in `plugin.json` is a placeholder, and until it is
replaced "Sign in" says so. To register one: github.com, Settings, Developer settings, OAuth Apps, "New OAuth App". The homepage and
the callback address can be any address of yours, the device login does not use them. Turn on "Enable Device Flow" and put the
Client ID into `plugin.json`; no client secret is needed. The scope is `repo`, because GitHub has no smaller one for private pull
requests. A GitHub App works too: give it the repository permission "Pull requests: Read and write", leave `scopes` out and
install it for the repositories.

**What it does not do.** It begins no new comment and resolves none: GitHub's REST interface cannot resolve. Reviews without a
line and the talk below the pull request are not shown. It shows the newest comments, up to 1,000 of them. Open the
repository's own folder, not one inside it: GitHub's paths begin there. What people wrote on GitHub is shown as plain text and
never sent to the agent. The plugin's store keeps the number of the pull request, and no comment.
