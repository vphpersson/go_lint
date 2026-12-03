package slog_ecs

// fieldSets are the names ECS defines as objects, each with one of its fields to suggest in place of
// a plain value: every field set of ECS 9.5.0, those it nests only under others (as, geo, hash, os,
// pe, x509, ...) included, since the Filebeat template the logs are indexed with maps them at the top
// level too; the objects of its tracing field set (span, trace, transaction); and labels, the one
// object among its base fields. message and tags, the base fields' other names, are plain values.
var fieldSets = map[string]string{
	"agent":            "agent.name",
	"as":               "as.number",
	"client":           "client.address",
	"cloud":            "cloud.provider",
	"code_signature":   "code_signature.subject_name",
	"container":        "container.id",
	"data_stream":      "data_stream.dataset",
	"destination":      "destination.address",
	"device":           "device.id",
	"dll":              "dll.name",
	"dns":              "dns.question.name",
	"ecs":              "ecs.version",
	"elf":              "elf.architecture",
	"email":            "email.subject",
	"entity":           "entity.id",
	"entity_reference": "entity_reference.entity.id",
	"error":            "error.message",
	"event":            "event.action",
	"faas":             "faas.name",
	"file":             "file.path",
	"gen_ai":           "gen_ai.provider.name",
	"geo":              "geo.country_iso_code",
	"group":            "group.name",
	"hash":             "hash.sha256",
	"host":             "host.name",
	"http":             "http.request.method",
	"interface":        "interface.name",
	"labels":           "labels.<name>",
	"log":              "log.logger",
	"macho":            "macho.sections.name",
	"network":          "network.protocol",
	"observer":         "observer.name",
	"orchestrator":     "orchestrator.type",
	"organization":     "organization.name",
	"os":               "os.name",
	"package":          "package.name",
	"pe":               "pe.original_file_name",
	"process":          "process.pid",
	"registry":         "registry.path",
	"related":          "related.ip",
	"risk":             "risk.static_level",
	"rule":             "rule.name",
	"server":           "server.address",
	"service":          "service.name",
	"source":           "source.address",
	"span":             "span.id",
	"threat":           "threat.group.name",
	"tls":              "tls.version",
	"trace":            "trace.id",
	"transaction":      "transaction.id",
	"url":              "url.full",
	"user":             "user.name",
	"user_agent":       "user_agent.original",
	"vlan":             "vlan.id",
	"volume":           "volume.mount_name",
	"vulnerability":    "vulnerability.id",
	"x509":             "x509.serial_number",
}

// errorFieldSet is the field set an error is written as by utils_go's error logger, from the error put
// in the context, rather than as an attribute of the call.
const errorFieldSet = "error"

// slogKeys are the keys slog writes in every line itself, with the time, the level and the message: an
// attribute of the same name is a second key of that name in the JSON object, which Elasticsearch
// refuses to decode.
var slogKeys = map[string]bool{
	"time":  true,
	"level": true,
	"msg":   true,
}

// messageKey is the field the pipeline keeps the journal's raw line in, which an attribute of that
// name overwrites.
const messageKey = "message"
