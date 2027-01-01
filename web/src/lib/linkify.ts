const URL_RE = /\bhttps?:\/\/[^\s<>"']+/gi;

function escapeHtml(value: string): string {
	return value
		.replace(/&/g, '&amp;')
		.replace(/</g, '&lt;')
		.replace(/>/g, '&gt;')
		.replace(/"/g, '&quot;')
		.replace(/'/g, '&#39;');
}

function trimTrailing(url: string): { url: string; trailing: string } {
	let end = url.length;
	while (end > 0) {
		const ch = url[end - 1];
		if ('.,;:!?'.includes(ch)) {
			end--;
			continue;
		}
		if (ch === ')') {
			const open = (url.slice(0, end).match(/\(/g) ?? []).length;
			const close = (url.slice(0, end).match(/\)/g) ?? []).length;
			if (close > open) {
				end--;
				continue;
			}
		}
		if (ch === ']') {
			const open = (url.slice(0, end).match(/\[/g) ?? []).length;
			const close = (url.slice(0, end).match(/\]/g) ?? []).length;
			if (close > open) {
				end--;
				continue;
			}
		}
		break;
	}
	return { url: url.slice(0, end), trailing: url.slice(end) };
}

/**
 * Linkify explicit http(s) URLs in plain-text email bodies.
 * All text is HTML-escaped first; only sanitized, server-generated anchors are
 * emitted, so untrusted message content never becomes raw HTML.
 */
export function linkifyPlainText(text: string): string {
	let out = '';
	let last = 0;
	for (const match of text.matchAll(URL_RE)) {
		const start = match.index ?? 0;
		out += escapeHtml(text.slice(last, start));
		const { url, trailing } = trimTrailing(match[0]);
		if (!url) {
			out += escapeHtml(match[0]);
		} else {
			out +=
				`<a href="${escapeHtml(url)}" target="_blank" rel="noopener noreferrer">` +
				`${escapeHtml(url)}</a>` +
				escapeHtml(trailing);
		}
		last = start + match[0].length;
	}
	out += escapeHtml(text.slice(last));
	return out;
}
