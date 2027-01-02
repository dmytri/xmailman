# Self-service archived post resend

An authenticated Member who can read a list's archive can ask to be sent a
copy of one archived post again, for example to reply to a thread from before
they joined or because they lost the original.

**Decision — recipient is always the signed-in subscriber.** The archive
detail page offers "Email me this post", backed by
`POST /api/lists/{domain}/{list}/archives/{id}/send`. The endpoint uses the
same Active/Held subscription membership check as archive reads, takes no
recipient parameter, and queues the copy only to the session Subscriber's
address. `rate_limits.archive_resend_per_hour` (default 10) caps per-member
requests using the existing in-memory limiter.

**Decision — reuse list-post formatting, preserve threading headers.** The
archived raw MIME bytes are passed through `ModifyMessage` with a `ResentTo`
option:

- `To` becomes the requester; original `Cc`/`Bcc` are removed;
- `From` uses the normal DMARC-safe list munging;
- `Reply-To` is the list address so a reply goes back to the list;
- list headers and footer are applied with the requester's unsubscribe URL;
- original `Message-ID`, `In-Reply-To`, `References`, `Date`, and attachments
  are preserved so replies thread to the original conversation;
- `X-XMailman-Archive-Resend: yes` marks the personal copy.

The copy is enqueued through the normal outbound queue with the requester's
VERP envelope sender, is not re-archived, and is not run through moderation.

**Considered Options**:
- **Generate a new wrapper Message-ID** — rejected: replies would start a new
  thread instead of connecting to the old post.
- **Use a forward-style wrapper body** — rejected: it would not use the list
  formatting/footer and would complicate replying to the list.
- **Accept a recipient address** — rejected: it would turn the list into an
  open mail relay; recipient is always the authenticated member.
- **Reinject through the inbound pipeline** — rejected: unnecessary moderation
  and distribution work for a post already archived/approved.
