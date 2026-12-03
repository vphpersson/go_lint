package flagged

import (
	"context"
	"log/slog"
	"net/netip"
	"time"

	"logger"
)

const userKey = "user"

type name string

// redacted is written as itself by encoding/json, which does not call LogValue.
type redacted string

func (redacted) LogValue() slog.Value { return slog.StringValue("redacted") }

type failure struct{}

func (*failure) Error() string { return "failure" }

func attributeConstructors(user string, count int, size uint64, duration time.Duration, at time.Time) {
	slog.Info("m", slog.String("user", user))               // want `"user" is an ECS object, and Elasticsearch refuses the whole line with a plain value there; log one of its fields, such as user.name, with slog.Group\("user", \.\.\.\) or a dotted key, or name the attribute for what it holds`
	slog.Info("m", slog.Int("process", count))              // want `"process" is an ECS object.*such as process.pid`
	slog.Info("m", slog.Int64("event", int64(count)))       // want `"event" is an ECS object`
	slog.Info("m", slog.Uint64("file", size))               // want `"file" is an ECS object.*such as file.path`
	slog.Info("m", slog.Float64("risk", 0.5))               // want `"risk" is an ECS object`
	slog.Info("m", slog.Bool("tls", true))                  // want `"tls" is an ECS object`
	slog.Info("m", slog.Duration("span", duration))         // want `"span" is an ECS object`
	slog.Info("m", slog.Time("trace", at))                  // want `"trace" is an ECS object`
	slog.Info("m", slog.String(userKey, user))              // want `"user" is an ECS object`
	slog.Info("m", slog.String("labels", "a"))              // want `"labels" is an ECS object.*such as labels.<name>`
	slog.Info("m", slog.String("entity", "a"))              // want `"entity" is an ECS object`
	slog.Info("m", slog.String("x509", "a"))                // want `"x509" is an ECS object`
	slog.Info("m", slog.String("geo", "a"))                 // want `"geo" is an ECS object`
	slog.Info("m", slog.String("user_agent", "curl"))       // want `"user_agent" is an ECS object`
	slog.Info("m", slog.String("url", "https://a.example")) // want `"url" is an ECS object.*such as url.full`
}

func errors(err error, typed *failure) {
	slog.Error("m", slog.Any("error", err))         // want `"error" is an ECS object, and Elasticsearch refuses the whole line with a plain value there; put the error in the context with WithError and log with ErrorContext`
	slog.Error("m", "error", err)                   // want `"error" is an ECS object.*WithError`
	slog.Error("m", "error", typed)                 // want `"error" is an ECS object.*WithError`
	slog.Error("m", slog.String("error", "boom"))   // want `"error" is an ECS object.*WithError`
	slog.Error("m", slog.Any("error", err.Error())) // want `"error" is an ECS object.*WithError`
}

func anyValues(user name, address netip.Addr, addresses []string, body []byte, at time.Time, pointer *time.Time, count *int, matrix [][]int) {
	slog.Info("m", slog.Any("user", user))             // want `"user" is an ECS object`
	slog.Info("m", slog.Any("source", address))        // want `"source" is an ECS object`
	slog.Info("m", slog.Any("related", addresses))     // want `"related" is an ECS object`
	slog.Info("m", slog.Any("file", body))             // want `"file" is an ECS object`
	slog.Info("m", slog.Any("event", at))              // want `"event" is an ECS object`
	slog.Info("m", slog.Any("event", pointer))         // want `"event" is an ECS object`
	slog.Info("m", slog.Any("process", count))         // want `"process" is an ECS object`
	slog.Info("m", slog.Any("host", 5))                // want `"host" is an ECS object`
	slog.Info("m", slog.Any("vlan", matrix))           // want `"vlan" is an ECS object`
	slog.Info("m", slog.Any("host", slog.IntValue(1))) // want `"host" is an ECS object`
}

func keyValues(ctx context.Context, user string, address string, err error) {
	slog.Info("m", "user", user)                                      // want `"user" is an ECS object`
	slog.Debug("m", "client", address)                                // want `"client" is an ECS object`
	slog.Warn("m", "destination", address)                            // want `"destination" is an ECS object`
	slog.Error("m", "server", address)                                // want `"server" is an ECS object`
	slog.InfoContext(ctx, "m", "source", address)                     // want `"source" is an ECS object`
	slog.DebugContext(ctx, "m", "host", address)                      // want `"host" is an ECS object`
	slog.WarnContext(ctx, "m", "group", "admins")                     // want `"group" is an ECS object`
	slog.ErrorContext(ctx, "m", "error", err)                         // want `"error" is an ECS object`
	slog.Log(ctx, slog.LevelInfo, "m", "service", "a")                // want `"service" is an ECS object`
	slog.LogAttrs(ctx, slog.LevelInfo, "m", slog.String("http", "a")) // want `"http" is an ECS object`
	slog.With("dns", "a").Info("m")                                   // want `"dns" is an ECS object`
	slog.Info("m", "count", 1, "user", user)                          // want `"user" is an ECS object`
	slog.Info("m", slog.Int("count", 1), "user", user)                // want `"user" is an ECS object`
	// slog writes the int as a value of its own, under !BADKEY, and pairs what follows.
	slog.Info("m", 42, "user", user) // want `"user" is an ECS object`
}

func loggerMethods(ctx context.Context, logger *slog.Logger, user string) {
	logger.Info("m", "user", user)                                       // want `"user" is an ECS object`
	logger.Debug("m", "user", user)                                      // want `"user" is an ECS object`
	logger.Warn("m", "user", user)                                       // want `"user" is an ECS object`
	logger.Error("m", "user", user)                                      // want `"user" is an ECS object`
	logger.InfoContext(ctx, "m", "user", user)                           // want `"user" is an ECS object`
	logger.ErrorContext(ctx, "m", slog.String("user", user))             // want `"user" is an ECS object`
	logger.Log(ctx, slog.LevelWarn, "m", "user", user)                   // want `"user" is an ECS object`
	logger.LogAttrs(ctx, slog.LevelWarn, "m", slog.String("user", user)) // want `"user" is an ECS object`
	logger.With("user", user).Info("m", "url", "https://a.example")      // want `"user" is an ECS object` `"url" is an ECS object`
	derived := logger.With("count", 1)
	derived.Info("m", "file", "/a") // want `"file" is an ECS object`
}

func embedded(log *logger.Logger, user string, err error) {
	log.Info("m", "user", user)                                        // want `"user" is an ECS object`
	log.Warn("m", slog.String("url", "https://a.example"))             // want `"url" is an ECS object`
	log.With("file", "/a").Info("m")                                   // want `"file" is an ECS object`
	log.InfoContext(context.Background(), "m", slog.Any("error", err)) // want `"error" is an ECS object`
	log.Logger.Info("m", "host", "a")                                  // want `"host" is an ECS object`
}

func attrLiterals(user string, host string) {
	slog.Info("m", slog.Attr{Key: "user", Value: slog.StringValue(user)})                                             // want `"user" is an ECS object`
	slog.Info("m", slog.Attr{"host", slog.IntValue(1)})                                                               // want `"host" is an ECS object`
	slog.Info("m", slog.Attr{Key: "file", Value: slog.AnyValue(user)})                                                // want `"file" is an ECS object`
	slog.Info("m", slog.Attr{Value: slog.TimeValue(time.Now()), Key: "event"})                                        // want `"event" is an ECS object`
	slog.LogAttrs(context.Background(), slog.LevelInfo, "m", slog.Attr{Key: "server", Value: slog.StringValue(host)}) // want `"server" is an ECS object`
}

// A group without a key has its attributes written in its place, at the top level.
func inlineGroups(user string, host string) {
	slog.Info("m", slog.Group("", slog.String("user", user)))                             // want `"user" is an ECS object`
	slog.Info("m", slog.Group("", "url", "https://a.example"))                            // want `"url" is an ECS object`
	slog.Info("m", slog.Attr{Key: "", Value: slog.GroupValue(slog.String("host", host))}) // want `"host" is an ECS object`
	slog.Info("m", slog.Group("", slog.Group("", slog.String("level", "x"))))             // want `"level" is a key slog writes itself`
}

func slogKeys(at time.Time, branch int) {
	slog.Info("m", "level", branch)                                 // want `"level" is a key slog writes itself, and a second one leaves the line undecodable JSON; name the attribute for what it holds, or put it in a group`
	slog.Info("m", slog.Time("time", at))                           // want `"time" is a key slog writes itself`
	slog.Info("m", slog.String("msg", "a"))                         // want `"msg" is a key slog writes itself`
	slog.Info("m", slog.LevelKey, branch)                           // want `"level" is a key slog writes itself`
	slog.Info("m", slog.Group("level", slog.Int("branch", branch))) // want `"level" is a key slog writes itself`
	slog.Info("m", slog.Any("time", struct{ At time.Time }{at}))    // want `"time" is a key slog writes itself`
	slog.With("msg", "a")                                           // want `"msg" is a key slog writes itself`
	slog.Info("m", "message", "a")                                  // want `"message" overwrites the journal's raw line in the log pipeline; name the attribute for what it holds, or put it in a group`
	slog.Info("m", slog.Group("message", slog.String("id", "a")))   // want `"message" overwrites the journal's raw line`
}

// A slice literal spread into a call is seen into.
func spreadLiterals(ctx context.Context, user string) {
	slog.Info("m", []any{"user", user}...)                                                               // want `"user" is an ECS object`
	slog.LogAttrs(ctx, slog.LevelInfo, "m", []slog.Attr{slog.String("file", "/a")}...)                   // want `"file" is an ECS object`
	slog.Info("m", slog.Group("", []any{"url", "https://a.example"}...))                                 // want `"url" is an ECS object`
	slog.Info("m", slog.Attr{Key: "", Value: slog.GroupValue([]slog.Attr{slog.String("host", "a")}...)}) // want `"host" is an ECS object`
}

// encoding/json writes the elements of a slice as themselves, a LogValuer's as its kind.
func elements(names []redacted) {
	slog.Info("m", slog.Any("related", names)) // want `"related" is an ECS object`
}

func arrays(digest [32]byte, addresses [2]string) {
	slog.Info("m", slog.Any("hash", digest))       // want `"hash" is an ECS object`
	slog.Info("m", slog.Any("related", addresses)) // want `"related" is an ECS object`
}

func records(record slog.Record, user string) {
	record.Add("user", user)                   // want `"user" is an ECS object`
	record.AddAttrs(slog.String("file", "/a")) // want `"file" is an ECS object`
	record.Add("level", 1)                     // want `"level" is a key slog writes itself`
}

// A local slice spread into a call is seen into, by what is assigned to it.
func localSlices(ctx context.Context, user string, err error) {
	args := []any{"count", 1, "user", user} // want `"user" is an ECS object`
	args = append(args, "error", err)       // want `"error" is an ECS object`
	slog.InfoContext(ctx, "m", args...)

	attrs := []slog.Attr{slog.String("file", "/a")} // want `"file" is an ECS object`
	attrs = append(attrs, slog.String("host", "a")) // want `"host" is an ECS object`
	slog.LogAttrs(ctx, slog.LevelInfo, "m", attrs...)

	var declared []any
	if user != "" {
		declared = append(declared, "url", "https://a.example") // want `"url" is an ECS object`
	}
	slog.Info("m", declared...)

	made := make([]any, 0, 4)
	made = append(made, []any{"source", "a"}...) // want `"source" is an ECS object`
	made = append(made, slog.Group("user", slog.String("name", user)))
	slog.Info("m", made...)
	// Spread into a second call, the same attribute is reported once.
	slog.Warn("m", made...)

	var record slog.Record
	added := []any{"level", 1} // want `"level" is a key slog writes itself`
	record.Add(added...)
}

// logf forwards to slog within the package.
func logf(message string, args ...any) { // want logf:"forwards keys and values to slog"
	slog.Info(message, args...)
}

// A function that forwards its variadic arguments to slog has them checked where it is called.
func forwarders(log *logger.Logger, err error, user string) {
	logger.LogError("m", err, slog.Default(), "hash", "abc") // want `"hash" is an ECS object`
	log.Attrs("m", slog.String("user", user))                // want `"user" is an ECS object`
	logger.Appended("m", "url", "https://a.example")         // want `"url" is an ECS object`
	logger.Chain("m", "level", 1)                            // want `"level" is a key slog writes itself`
	logf("m", "user", user)                                  // want `"user" is an ECS object`

	args := []any{"host", "a"} // want `"host" is an ECS object`
	logger.LogError("m", err, slog.Default(), args...)
}

// A method expression is given its receiver first.
func methodExpressions(base *slog.Logger, user string) {
	(*slog.Logger).Info(base, "m", "user", user)                                        // want `"user" is an ECS object`
	(*slog.Logger).Info(base, "error", "detail", "x", "url", "a")                       // want `"url" is an ECS object`
	(*slog.Logger).With(base, slog.String("file", "/a"))                                // want `"file" is an ECS object`
	(*logger.Logger).Attrs(&logger.Logger{Logger: base}, "m", slog.String("host", "a")) // want `"host" is an ECS object`
	(*logger.Logger).KeyValues(&logger.Logger{Logger: base}, "m", "user", user)         // want `"user" is an ECS object`
}

// A group opened under a key slog writes itself.
func withGroupNames(base *slog.Logger) {
	base.WithGroup("level").Info("m", "branch", 1) // want `"level" is a key slog writes itself`
	base.WithGroup("message").Info("m", "id", "a") // want `"message" overwrites the journal's raw line`
	(*slog.Logger).WithGroup(base, "time")         // want `"time" is a key slog writes itself`
	base.WithGroup("").WithGroup("msg")            // want `"msg" is a key slog writes itself`
}

// WithGroup("") returns the logger it is called on.
func emptyGroupName(base *slog.Logger, user string) {
	base.WithGroup("").Info("m", "user", user) // want `"user" is an ECS object`
	same := base.WithGroup("")
	same.Info("m", "url", "https://a.example") // want `"url" is an ECS object`
}

func groupAttrs(user string) {
	slog.Info("m", slog.GroupAttrs("", slog.String("user", user)))                 // want `"user" is an ECS object`
	slog.Info("m", slog.GroupAttrs("level", slog.Int("branch", 1)))                // want `"level" is a key slog writes itself`
	slog.Info("m", slog.GroupAttrs("", []slog.Attr{slog.String("file", "/a")}...)) // want `"file" is an ECS object`
}

// A group value under the empty key is written in its place.
func emptyKeys(user string) {
	slog.Info("m", slog.Attr{Value: slog.GroupValue(slog.String("user", user))})           // want `"user" is an ECS object`
	slog.Info("m", slog.Any("", slog.GroupValue(slog.String("url", "https://a.example")))) // want `"url" is an ECS object`
	slog.Info("m", "", []slog.Attr{slog.String("host", "a")})                              // want `"host" is an ECS object`
	slog.Info("m", "", slog.AnyValue([]slog.Attr{slog.String("file", "/a")}))              // want `"file" is an ECS object`
	slog.Info("m", slog.Attr{"", slog.GroupValue(slog.Int("level", 1))})                   // want `"level" is a key slog writes itself`
}

// A function's result is grouped only when it is derived with WithGroup; a struct literal is grouped
// only in the fields given grouped loggers.
type app struct {
	log      *slog.Logger
	auditLog *slog.Logger // want auditLog:"holds a grouped logger"
}

func ungroupedResults(base *slog.Logger, audit *slog.Logger, user string) {
	plain := func() *slog.Logger { return base }
	plain().Info("m", "user", user) // want `"user" is an ECS object`

	slog.Default().With("acl", audit.WithGroup("admin")).Info("m", "url", "https://a.example") // want `"url" is an ECS object`

	a := &app{log: base, auditLog: base.WithGroup("audit")}
	a.log.Info("m", "file", "/a") // want `"file" is an ECS object`

	base.With("enabled", a.auditLog.Enabled(context.Background(), slog.LevelDebug)).Info("m", "host", "a") // want `"host" is an ECS object`
}

type namedSet []string

// A LogValue that does not return a slog.Value is not slog's, and the value is written as its kind.
type notValuer string

func (notValuer) LogValue() string { return "x" }

// A pointer-receiver MarshalText is called on a slice's elements, which are addressable.
type pointerText struct{ value string }

func (p *pointerText) MarshalText() ([]byte, error) { return []byte(p.value), nil }

func methodSignatures(name notValuer, texts []pointerText, set namedSet) {
	slog.Info("m", "user", name)               // want `"user" is an ECS object`
	slog.Info("m", slog.Any("related", texts)) // want `"related" is an ECS object`
	slog.Info("m", "group", set)               // want `"group" is an ECS object`
}

// log/slog's own WithGroup gives a logger's handler a grouped one, which says nothing of this logger's.
func handlerOfALogger(base *slog.Logger, user string) {
	slog.New(base.Handler()).Info("m", "user", user) // want `"user" is an ECS object`
}

// An attribute is one wherever it is in a []slog.Attr.
func keyedAttrs(ctx context.Context, user string) {
	slog.LogAttrs(ctx, slog.LevelInfo, "m", []slog.Attr{1: slog.String("user", user), 0: slog.String("id", user)}...) // want `"user" is an ECS object`
	slog.Info("m", "", []slog.Attr{1: slog.String("file", "/a")})                                                     // want `"file" is an ECS object`
	keyed := []slog.Attr{2: slog.String("host", "a")}                                                                 // want `"host" is an ECS object`
	slog.LogAttrs(ctx, slog.LevelInfo, "m", keyed...)
}

// An attribute without a value is written as null, under its key.
func withoutValue() {
	slog.Info("m", slog.Attr{Key: "level"}) // want `"level" is a key slog writes itself`
}

func times(at []time.Time) {
	slog.Info("m", slog.Any("event", at)) // want `"event" is an ECS object`
}

// The nil elements of a make are written one by one under !BADKEY, and pair nothing.
func made(n int, user string) {
	sized := make([]any, n)
	sized = append(sized, "user", user) // want `"user" is an ECS object`
	slog.Info("m", sized...)
}
