# Local review

Comment on lines of the changes, collect a few comments, and send them to the agent as one message.

In the desktop app, open Changes. Click a line number, or drag over several, and write. The comment stands under its lines and
can be edited, resolved and deleted. "Submit review" hands the new comments to the chat as one message; while the agent works
the message waits in the queue. Such a comment says "Handed to the chat". That is all the plugin knows: it is not told whether the
agent got the message or somebody removed it from the queue. A review too long for one message goes in parts: submit again. Saving an edit of the comment makes it new again, for the next review.

Comments belong to a chat and are kept in the plugin's store. They move with their code; one whose code changed stands above
the diff, and the message says so. A comment made in the view "Branch", which another plugin may open, stays in "Branch"
because its commits may differ from the folder and the chat.

In a chat also: `/local-review comment main.go:12-14 Why?`, `list`, `edit <id> <text>`, `resolve <id>`, `delete <id>`, `submit`.
