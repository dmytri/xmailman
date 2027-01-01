# DMARC-safe From munging for list posts

List posts are sent by the list's authenticated domain (for example Mailgun
signs `mail.asym.me`), but an unmodified message keeps the author's `From:`
domain (for example `dk@trick.ca`). When the author's domain publishes a
restrictive DMARC policy (`p=quarantine` or `p=reject`), neither the list's
DKIM nor its SPF aligns with that `From:` domain, so receivers and forwarding
services such as addy.io report DMARC failure.

**Decision — always munge `From` on delivered list posts.** Before delivery,
`ModifyMessage` rewrites:

    From: "Author Name" <author@example.org>

to:

    From: "Author Name via listname" <listname@listdomain>

using a correctly encoded RFC 5322 address. The original author remains in
the display name; the envelope sender and DKIM signing domain stay on the
list's domain, so SPF/DKIM/DMARC alignment is consistent for every post.
Messages stored in the archive keep the original `From:` (the archive is the
historical record); only outgoing list copies are munged. List notifications
(confirmations, holds, bounces, digests) already send as the list domain and
are unaffected.

**Considered Options**:
- **Munge only when `_dmarc.<sender-domain>` says quarantine/reject** —
  rejected: adds DNS lookups/latency and caching to delivery, and still
  leaves forwarded messages from `p=none` domains inconsistent.
- **Leave `From` untouched and rely on ARC** — rejected: ARC support is
  uneven, and forwarding services still display DMARC-failure warnings.
- **Rewrite only the address, keep the display name without “via”** —
  rejected: hides that the message came through a list; “via listname” makes
  the transformation explicit.
