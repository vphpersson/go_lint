package pii

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// reservedTopLevelDomains are the top-level domains that name no one's mail: those RFC 2606 and RFC 6761 reserve, .local for multicast DNS, .internal for private networks, and .arpa for infrastructure.
var reservedTopLevelDomains = map[string]struct{}{
	"arpa":      {},
	"example":   {},
	"internal":  {},
	"invalid":   {},
	"local":     {},
	"localhost": {},
	"test":      {},
}

// exampleDomains are the domains RFC 2606 reserves for examples. Others named example, such as example.se or example.co.uk, are ordinary domains that anyone may register and receive mail at.
var exampleDomains = []string{"example.com", "example.net", "example.org"}

// fileExtensions are file name extensions that are not top-level domains, so that logo@2x.png and Title-Group@SITE.mkv are file names rather than addresses.
var fileExtensions = map[string]struct{}{
	"aac": {}, "avi": {}, "avif": {}, "bmp": {}, "cjs": {}, "css": {}, "csv": {}, "eot": {}, "flac": {},
	"flv": {}, "gif": {}, "go": {}, "gz": {}, "heic": {}, "htm": {}, "html": {}, "ico": {}, "idx": {},
	"iso": {}, "jpeg": {}, "jpg": {}, "js": {}, "json": {}, "jsx": {}, "less": {}, "lock": {}, "m4a": {},
	"m4v": {}, "map": {}, "mjs": {}, "mkv": {}, "mod": {}, "mp3": {}, "mp4": {}, "mts": {}, "nfo": {},
	"ogg": {}, "opus": {}, "otf": {}, "pdf": {}, "png": {}, "scss": {}, "srt": {}, "sub": {}, "sum": {},
	"svg": {}, "tar": {}, "tgz": {}, "tif": {}, "tiff": {}, "toml": {}, "torrent": {}, "ts": {}, "tsx": {},
	"ttf": {}, "txt": {}, "vtt": {}, "wasm": {}, "wav": {}, "webm": {}, "webp": {}, "wmv": {}, "woff": {},
	"woff2": {}, "xml": {}, "yaml": {}, "yml": {}, "zst": {},
}

// systemdUnitTypes are the types systemd ends a unit's name with, which are not top-level domains, so that getty@tty1.service and netctl@home.service are units rather than addresses.
var systemdUnitTypes = map[string]struct{}{
	"automount": {}, "device": {}, "mount": {}, "path": {}, "scope": {}, "service": {}, "slice": {},
	"socket": {}, "swap": {}, "target": {}, "timer": {},
}

// machineDomains are domains, with their subdomains, whose addresses name machines and resources rather than people: Google Cloud service accounts, and the IAM database users Cloud SQL makes of them by dropping .gserviceaccount.com; Google Calendar's group, holiday and resource calendars; the host Gmail puts in its Message-IDs; and OpenSSH's protocol extensions, which RFC 4251 names name@domain, as keepalive@openssh.com.
var machineDomains = []string{
	"gserviceaccount.com",
	"iam",
	"calendar.google.com",
	"mail.gmail.com",
	"openssh.com",
}

// roleMailboxes are local parts that name a function rather than a person: the no-reply addresses, the mailboxes RFC 2142 gives to network operations, the registry every Swedish authority receives its mail in, and the account SSH remotes log in as.
var roleMailboxes = map[string]struct{}{
	"abuse":         {},
	"do-not-reply":  {},
	"donotreply":    {},
	"git":           {},
	"hostmaster":    {},
	"mailer-daemon": {},
	"no-reply":      {},
	"noc":           {},
	"noreply":       {},
	"postmaster":    {},
	"registrator":   {},
	"security":      {},
	"webmaster":     {},
}

// findEmailAddresses finds email addresses, leaving out those at reserved domains and those of role mailboxes.
func findEmailAddresses(text string) []*candidate {
	var candidates []*candidate
	for at := 0; at < len(text); at++ {
		if text[at] != '@' {
			continue
		}
		if match := emailAddressAt(text, at); match != nil {
			candidates = append(candidates, &candidate{match: match})
			at = match.End - 1
		}
	}
	return candidates
}

func isLocalPartByte(b byte) bool {
	return isAlphanumeric(b) || strings.IndexByte("._%+-", b) >= 0
}

func isDomainByte(b byte) bool {
	return isAlphanumeric(b) || b == '.' || b == '-'
}

func isSpace(b byte) bool {
	return strings.IndexByte(" \t\n\r\v\f", b) >= 0
}

// localPartStart returns where the local part of an address starts, given the position of its "@". Beside the ASCII characters of addresses, it takes in letters and digits of any script, as internationalized addresses have them.
func localPartStart(text string, at int) int {
	start := at
	for start > 0 {
		if b := text[start-1]; b < utf8.RuneSelf {
			if !isLocalPartByte(b) {
				break
			}
			start--
			continue
		}
		r, size := utf8.DecodeLastRuneInString(text[:start])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			break
		}
		start -= size
	}
	for start < at && text[start] == '.' {
		start++
	}
	return start
}

// emailAddressAt reads an email address around the "@" at at.
func emailAddressAt(text string, at int) *Match {
	start := localPartStart(text, at)
	local := text[start:at]
	if !isLocalPart(local) {
		return nil
	}
	// $USER@host is a shell variable; \w+@host and [a-z]+@host are regular expressions, and %[1]s@host is a formatting verb.
	if start > 0 && strings.IndexByte(`$\]`, text[start-1]) >= 0 {
		return nil
	}
	if isURLUserinfo(text, start) {
		return nil
	}

	end := at + 1
	for end < len(text) && isDomainByte(text[end]) {
		end++
	}
	for end > at+1 && (text[end-1] == '.' || text[end-1] == '-') {
		end--
	}

	domain := text[at+1 : end]
	if !isDomain(domain) {
		return nil
	}

	if end < len(text) {
		next := text[end]
		if next == '@' || next == '_' || continuesWord(text[end:]) {
			return nil
		}
		// git@github.com:owner/repository and user@host:22 are SSH addresses.
		if next == ':' && end+1 < len(text) && !isSpace(text[end+1]) {
			return nil
		}
	}

	if isReservedDomain(domain) || isMachineDomain(domain) || isRoleMailbox(local) {
		return nil
	}

	return &Match{Kind: KindEmailAddress, Start: start, End: end}
}

// continuesWord reports whether text starts with a letter or digit outside ASCII, which would make it part of the word before it.
func continuesWord(text string) bool {
	if text == "" || text[0] < utf8.RuneSelf {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text)
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// isLocalPart reports whether text may be the local part of an address: one that starts with a letter or a digit, so that the "+" of a pattern such as .+@host is not taken for one. A "%" is taken for a formatting verb, as in "%s@example.com", rather than for the percent hack of old.
func isLocalPart(text string) bool {
	if len(text) == 0 || len(text) > 64 {
		return false
	}
	first, _ := utf8.DecodeRuneInString(text)
	return (unicode.IsLetter(first) || unicode.IsDigit(first)) &&
		!strings.Contains(text, "%") &&
		!strings.Contains(text, "..") &&
		!strings.HasSuffix(text, ".")
}

// isURLUserinfo reports whether the local part starting at start is the user information of a URL, as in https://user:password@host, rather than an address. An address after the authority of a URL, in its path, query or fragment, is still one, and so is one after a comma or semicolon, which separate the items of a list.
func isURLUserinfo(text string, start int) bool {
	tokenStart := strings.LastIndexAny(text[:start], " \t\n\r\v\f\"'`<>()[]{},;") + 1
	_, authority, hasScheme := strings.Cut(text[tokenStart:start], "://")
	return hasScheme && !strings.ContainsAny(authority, "/?#")
}

// isDomain reports whether text is a domain name of at least two labels whose top-level domain is made of letters and is neither a file name extension nor a systemd unit type.
func isDomain(text string) bool {
	if len(text) > 253 {
		return false
	}

	labels := strings.Split(text, ".")
	if len(labels) < 2 {
		return false
	}

	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
	}

	topLevelDomain := labels[len(labels)-1]
	if len(topLevelDomain) < 2 {
		return false
	}
	for i := range len(topLevelDomain) {
		if !isLetter(topLevelDomain[i]) {
			return false
		}
	}

	_, isFileExtension := fileExtensions[strings.ToLower(topLevelDomain)]
	_, isUnitType := systemdUnitTypes[strings.ToLower(topLevelDomain)]
	return !isFileExtension && !isUnitType
}

// isReservedDomain reports whether a domain is reserved: under a reserved top-level domain, or one of the example domains or under one.
func isReservedDomain(domain string) bool {
	domain = strings.ToLower(domain)
	if _, ok := reservedTopLevelDomains[domain[strings.LastIndexByte(domain, '.')+1:]]; ok {
		return true
	}
	return isUnder(domain, exampleDomains)
}

// isUnder reports whether a lowercase domain is one of the given domains, or a subdomain of one.
func isUnder(domain string, parents []string) bool {
	for _, parent := range parents {
		if domain == parent || strings.HasSuffix(domain, "."+parent) {
			return true
		}
	}
	return false
}

// isMachineDomain reports whether a domain is, or is under, one of the machine domains.
func isMachineDomain(domain string) bool {
	return isUnder(strings.ToLower(domain), machineDomains)
}

// isRoleMailbox reports whether a local part, without any +subaddress, names a role mailbox, or a no-reply one whatever else it names, as payments-noreply and noreply-dmarc-support do.
func isRoleMailbox(local string) bool {
	local, _, _ = strings.Cut(strings.ToLower(local), "+")
	if _, ok := roleMailboxes[local]; ok {
		return true
	}
	return isNoReply(local)
}

// isNoReply reports whether a lowercase local part holds the word noreply or donotreply, or the words no reply or do not reply in a row, among words separated by dashes, dots and underscores.
func isNoReply(local string) bool {
	words := strings.FieldsFunc(local, func(r rune) bool { return r == '-' || r == '.' || r == '_' })
	for index, word := range words {
		switch {
		case word == "noreply" || word == "donotreply":
			return true
		case word == "reply" && index >= 1 && words[index-1] == "no":
			return true
		case word == "reply" && index >= 2 && words[index-1] == "not" && words[index-2] == "do":
			return true
		}
	}
	return false
}
