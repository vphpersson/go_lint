package clean

import (
	"context"
	"encoding"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"

	"logger"
)

type user struct {
	Name string `json:"name"`
}

// stringer is a struct with a String method, which the JSON handler does not call: it is written as
// an object.
type stringer struct{ value string }

func (s stringer) String() string { return s.value }

// marshaled writes whatever its MarshalJSON gives.
type marshaled string

func (m marshaled) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{"name": string(m)})
}

// marshaledError is an error the JSON handler writes with its MarshalJSON, not its message.
type marshaledError struct{}

func (marshaledError) Error() string                { return "failure" }
func (marshaledError) MarshalJSON() ([]byte, error) { return []byte(`{"message":"failure"}`), nil }

// valuer resolves to a value of its own when the line is written.
type valuer string

func (v valuer) LogValue() slog.Value { return slog.GroupValue(slog.String("name", string(v))) }

// key is a string type of its own, which slog does not take as a key.
type key string

func groupsAndDottedKeys(name string, address string) {
	slog.Info("m", slog.Group("user", slog.String("name", name)))
	slog.Info("m", slog.Group("source", "address", address))
	slog.Info("m", "user.name", name)
	slog.Info("m", slog.String("url.full", "https://a.example"))
	slog.Info("m", slog.String("error.message", "boom"))
	slog.Info("m", slog.Attr{Key: "user", Value: slog.GroupValue(slog.String("name", name))})
	slog.Info("m", slog.Any("user", slog.GroupValue(slog.String("name", name))))
	slog.Info("m", slog.Any("user", []slog.Attr{slog.String("name", name)}))
	slog.Info("m", "level.name", "x")
}

// Within a group, a name is a field of the group's object.
func withinGroups(name string) {
	slog.Info(
		"m",
		slog.Group(
			"upload",
			slog.String("user", name),
			"url", "https://a.example",
			slog.Int("level", 1),
			slog.String("message", "a"),
			"time", "now",
			slog.Group("", slog.String("file", "/a")),
		),
	)
}

func objectValues(name string, location *url.URL, err error) {
	slog.Info("m", slog.Any("user", user{Name: name}))
	slog.Info("m", slog.Any("user", &user{Name: name}))
	slog.Info("m", slog.Any("user", map[string]string{"name": name}))
	slog.Info("m", slog.Any("user", []user{{Name: name}}))
	slog.Info("m", slog.Any("user", []*user{{Name: name}}))
	slog.Info("m", "url", location)
	slog.Info("m", "user", stringer{value: name})
	slog.Info("m", "user", user{Name: name})
	slog.Info("m", "user", slog.String("name", name))
}

// Values whose shape cannot be told from their type are not reported.
func unknownValues(value any, err marshaledError, name valuer, other marshaled, logValue slog.Value) {
	slog.Info("m", slog.Any("user", value))
	slog.Info("m", "user", value)
	slog.Info("m", slog.Any("error", err))
	slog.Info("m", slog.Any("user", name))
	slog.Info("m", slog.Any("user", other))
	slog.Info("m", slog.Any("user", nil))
	slog.Info("m", slog.Any("user", logValue))
	slog.Info("m", slog.Attr{Key: "user", Value: logValue})
	slog.Info("m", slog.Attr{Key: "user"})
}

// A type parameter's type set may hold types the JSON handler writes otherwise: a json.Marshaler among
// the errors, or among the strings.
func genericValues[T any, E error, S ~string](value T, err E, name S) {
	slog.Info("m", slog.Any("user", value))
	slog.Info("m", slog.Any("error", err))
	slog.Info("m", "user", name)
}

func arrays(users [2]user) {
	slog.Info("m", slog.Any("user", users))
}

// encoding/json writes an error within a slice by its fields, as an object: the JSON handler's writing
// of an error as its message is for the value itself.
func errorElements(errs []error, err *marshaledError) {
	slog.Info("m", slog.Any("error", errs))
	slog.Info("m", slog.Any("error", err))
}

// Names ECS does not define as objects, and its plain top-level fields.
func otherNames(name string) {
	slog.Info("m", "username", name, "users", 3, "tags", "a", "branch_level", 2, "listener", "a")
	slog.Info("m", slog.String("users", name), slog.String("user_id", name))
}

func nonConstantKeys(name string) {
	keyName := "user"
	slog.Info("m", slog.String(keyName, name))
	slog.Info("m", keyName, name)
	slog.Info("m", strings.ToLower("USER"), name)
}

func pairing(name string, value any) {
	// A key of a string type of its own is written as a value under !BADKEY, as is the string after it.
	slog.Info("m", key("user"), name)
	// What an interface holds decides how slog pairs it, so nothing after it is checked.
	slog.Info("m", value, "user", name)
	// A key with no value after it is written as a value, under !BADKEY.
	slog.Info("m", "user")
	// "user" is the value of the key before it.
	slog.Info("m", "name", "user", "count", 1)
}

// Attributes made elsewhere, and slices spread into a call, cannot be seen into.
func elsewhere(name string, attrs []slog.Attr, args []any) {
	attr := slog.String("user", name)
	slog.Info("m", attr)
	slog.Info("m", args...)
	slog.LogAttrs(context.Background(), slog.LevelInfo, "m", attrs...)
	slog.Info("m", slog.Group("", args...))
}

type service struct {
	logger *slog.Logger // want logger:"holds a grouped logger"
}

// A logger derived with WithGroup writes its attributes within the group.
func withGroup(base *slog.Logger, name string) {
	base.WithGroup("upload").Info("m", "user", name)
	base.WithGroup("upload").With("level", 1).Info("m", "url", "https://a.example")

	grouped := base.WithGroup("upload")
	grouped.Info("m", "user", name)

	derived := grouped.With("count", 1)
	derived.Info("m", "file", "/a")

	handler := slog.NewJSONHandler(os.Stdout, nil).WithGroup("upload")
	fromHandler := slog.New(handler)
	fromHandler.Info("m", "user", name)

	s := service{logger: base.WithGroup("service")}
	s.logger.Info("m", "user", name)

	embedded := &logger.Logger{Logger: base.WithGroup("upload")}
	embedded.Info("m", "user", name)

	var declared = base.WithGroup("upload")
	declared.Info("m", "user", name)
}

func newService(base *slog.Logger) *service {
	return &service{logger: base.WithGroup("service")}
}

// The field is given a grouped logger where the service is made.
func (s *service) run(name string) {
	s.logger.Info("m", "user", name)
}

// A slice literal spread into a group is within it.
func spreadIntoAGroup(name string) {
	slog.Info("m", slog.Group("upload", []any{"user", name}...))
}

// The embedded logger's own Error adds its input to the error, not to the line.
func embeddedError(log *logger.Logger, err error) {
	log.Error("m", err, "user", "a")
}

// Attributes made for a group or a handler, rather than given to a logging call.
func replaceAttr(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 && attr.Key == slog.LevelKey {
		return slog.String("level", strings.ToLower(attr.Value.String()))
	}

	return slog.Attr{Key: "message", Value: attr.Value}
}

func fieldsOfAGroup(name string) slog.Attr {
	attrs := []any{slog.String("user", name), slog.String("url", "https://a.example")}

	return slog.Group("upload", attrs...)
}

// info is not slog's.
func info(message string, args ...any) {
	fmt.Println(message, args)
}

func notSlog(name string) {
	info("m", "user", name)
}

func redact([]any) {}

func replace(*[]any) {}

type arguments []any

func (a arguments) redact() {}

// A local slice is not seen into when an assignment to it cannot be, when the assignments may pair
// across each other, or when it may be changed other than by appending to it.
func localSlicesUnseen(user string, n int, extra []any) {
	// slog pairs "name" with "user", and the string after it is a key of no value.
	shifted := []any{"name"}
	shifted = append(shifted, "user", user)
	slog.Info("m", shifted...)

	unknown := []any{"user", user}
	unknown = append(unknown, extra...)
	slog.Info("m", unknown...)

	passed := []any{"user", user}
	redact(passed)
	slog.Info("m", passed...)

	indexed := []any{"user", user}
	indexed[1] = slog.GroupValue(slog.String("name", user))
	slog.Info("m", indexed...)

	fromAnother := []any{"name", user}
	fromAnother = append(extra, "user", user)
	slog.Info("m", fromAnother...)

	_, returned := twoValues()
	slog.Info("m", returned...)

	keyed := []any{1: user, 0: "user"}
	slog.Info("m", keyed...)

	reassigned := []any{"user", user}
	reassigned = extra
	slog.Info("m", reassigned...)

	cleared := []any{"name", user}
	cleared = nil
	cleared = append(cleared, "count", n)
	slog.Info("m", cleared...)

	addressed := []any{"user", user}
	replace(&addressed)
	slog.Info("m", addressed...)

	shared := []any{"name", user}
	other := append(shared, "user", user)
	slog.Info("m", shared...)
	slog.Info("m", other[1:]...)

	withMethods := arguments{"user", user}
	withMethods.redact()
	slog.Info("m", withMethods...)

	sliced := []any{"user", user, "url", "https://a.example"}
	sliced = sliced[2:]
	slog.Info("m", sliced...)

	grouped := []any{"user", user}
	slog.Info("m", slog.Group("upload", grouped...))
}

var packageArguments = []any{"user", "a"}

func packageLevel() {
	slog.Info("m", packageArguments...)
}

func twoValues() (error, []any) {
	return nil, nil
}

// What a parameter holds may not pair up, which would shift what is appended to it.
func appendedToAParameter(args []any, user string) {
	args = append(args, "user", user)
	slog.Info("m", args...)
}

// Functions that do not forward their variadic arguments to the top level of a line.
func notForwarders(user string) {
	logger.Grouped("m", "user", user)
	logger.Prepended("m", "user", user)
	logger.GroupedLogger(slog.Default(), "m", "user", user)
	logger.Values("m", slog.StringValue(user))
	_ = logger.Formatted("%s %s", "user", user)
}

// The arguments a forwarder is given go to a logger it is called on or with, which may be grouped.
func groupedForwarders(base *slog.Logger, err error, name string) {
	logger.LogError("m", err, base.WithGroup("upload"), "user", name)

	grouped := base.WithGroup("upload")
	logger.LogError("m", err, grouped, "user", name)

	(&logger.Logger{Logger: base.WithGroup("upload")}).Attrs("m", slog.String("user", name))
	(*logger.Logger).Attrs(&logger.Logger{Logger: base.WithGroup("upload")}, "m", slog.String("user", name))
}

// A method expression is given its receiver first: here the message is "error".
func methodExpressions(base *slog.Logger, name string) {
	(*slog.Logger).Info(base, "error", "detail", "x")
	(*slog.Logger).Info(base.WithGroup("upload"), "m", "user", name)
	(*slog.Logger).WithGroup(base, "upload").Info("m", "user", name)
}

// slog writes nothing for a group without attributes.
func emptyGroups() {
	slog.Info("m", slog.Group("time"))
	slog.Info("m", slog.GroupAttrs("level"))
	slog.Info("m", slog.Attr{Key: "msg", Value: slog.GroupValue()})
	slog.Info("m", slog.Any("message", slog.GroupValue()))
}

func groupAttrs(name string) {
	slog.Info("m", slog.GroupAttrs("user", slog.String("name", name)))
	slog.Info("m", slog.GroupAttrs("upload", slog.String("user", name), slog.Int("level", 1)))
}

// An indexed element puts the elements after it elsewhere: here index 1 is nil, and "user" is the value
// of "x".
func keyedLiterals(name string) {
	slog.Info("m", []any{"name", 2: "x", "user", "alice"}...)

	keyedLocal := []any{"name", 2: "x", "user", name}
	slog.Info("m", keyedLocal...)
}

// A grouped logger's group, under any name, is within its group.
func nestedGroupNames(base *slog.Logger) {
	base.WithGroup("upload").WithGroup("level").Info("m", "branch", 1)
}

// An Error method with parameters is not error's.
type withParameter struct{ A int }

func (withParameter) Error(int) string { return "" }

func errorWithParameters(value withParameter) {
	slog.Info("m", "event", value)
}

func rangeIntoElement(name string) {
	indexed := []any{"user", name}
	for indexed[1] = range []any{slog.GroupValue(slog.String("name", name))} {
	}
	slog.Info("m", indexed...)
}

func newGrouped() *slog.Logger { // want newGrouped:"returns a grouped logger"
	return slog.Default().WithGroup("upload")
}

func namedResult(base *slog.Logger) (logger *slog.Logger) { // want namedResult:"returns a grouped logger"
	logger = base.WithGroup("upload")

	return
}

// A logger returned by a function that derives it with WithGroup, here or in another package.
func groupedResults(base *slog.Logger, name string) {
	newGrouped().Info("m", "error", "x")

	fromFunction := newGrouped()
	fromFunction.Info("m", "user", name)

	namedResult(base).Info("m", "user", name)
	logger.NewGrouped().Info("m", "user", name)

	derive := func() *slog.Logger { return base.WithGroup("upload") }
	derive().Info("m", "user", name)

	loggers := map[string]*slog.Logger{"upload": base.WithGroup("upload")}
	loggers["upload"].Info("m", "user", name)

	for _, each := range []*slog.Logger{base.WithGroup("upload")} {
		each.Info("m", "user", name)
	}
}

type embeddedService struct {
	*slog.Logger // want Logger:"holds a grouped logger"
}

func newEmbeddedService(base *slog.Logger) *embeddedService {
	return &embeddedService{Logger: base.WithGroup("service")}
}

// The embedded logger is given a grouped one where the service is made.
func (s *embeddedService) run(name string) {
	s.Info("m", "user", name)
}

func embeddedAssignedLater(base *slog.Logger, name string) {
	s := &logger.Logger{}
	s.Logger = base.WithGroup("upload")
	s.Info("m", "error", "x")

	positional := &positionalService{base.WithGroup("upload")}
	positional.Warn("m", "user", name)
}

// The parameter is given a grouped logger by the caller.
func handle(log *slog.Logger, name string) {
	log.Info("m", "user", name)
}

func callsHandle(base *slog.Logger, name string) {
	handle(base.WithGroup("request"), name)
}

// A method of the right name and the wrong signature is not the one slog or encoding/json looks for.
type result struct{ A int }

func (result) Error() error { return nil }

type textual struct{ A int }

func (textual) MarshalText() (string, error) { return "", nil }

// What a non-error interface holds decides how it is written.
func interfaces(text encoding.TextMarshaler, stringer fmt.Stringer) {
	slog.Info("m", "event", result{A: 1})
	slog.Info("m", "event", textual{A: 1})
	slog.Info("m", "user", text)
	slog.Info("m", "user", stringer)
}

// A pointer-receiver MarshalJSON is called on a slice's elements, which are addressable; an array's,
// held in an interface, are not, and are written as their kind.
type pointerJSON string

func (p *pointerJSON) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{"name": string(*p)})
}

func addressableElements(names []pointerJSON) {
	slog.Info("m", slog.Any("user", names))
}

// A local slice is not seen into when it is overwritten, aliased, written through an element's address,
// assigned by a range, or spread into a call that may change it; nor is what is appended after the
// call, which reaches it only in a later turn of a loop.
func localSlicesChanged(name string, lists [][]any) {
	overwritten := []any{"user", name}
	overwritten = nil
	slog.Info("m", overwritten...)

	replaced := []any{"user", name}
	slog.Info("m", slog.Group("upload", replaced...))
	replaced = nil
	replaced = append(replaced, "count", 1)
	slog.Info("m", replaced...)

	late := []any{"count", 1}
	slog.Info("m", late...)
	late = append(late, "user", name)
	slog.Info("m", slog.Group("upload", late...))

	aliased := []any{"user", name}
	alias := aliased
	alias[1] = slog.GroupValue(slog.String("name", name))
	slog.Info("m", aliased...)

	resliced := []any{"user", name}
	view := resliced[:]
	view[1] = slog.GroupValue(slog.String("name", name))
	slog.Info("m", resliced...)

	addressed := []any{"user", name}
	element := &addressed[1]
	*element = slog.GroupValue(slog.String("name", name))
	slog.Info("m", addressed...)

	ranged := []any{"user", name}
	for _, ranged = range lists {
		slog.Info("m", ranged...)
	}

	scrubbed := []any{"user", name}
	scrub(scrubbed...)
	slog.Info("m", scrubbed...)
}

func scrub(args ...any) {
	args[0] = "user.name"
}

// Forwarders that change what they are given before logging it.
func changingForwarders(name string) {
	logger.Positional("m", "user", name)
	logger.Sanitized("m", "user", name)
	logger.Copied("m", "user", name)
	logger.Addressed("m", "user", name)
	logger.Scrubbed("m", "user", name)
}

// A package's logger given a grouped one by another package.
func packageLogger(base *slog.Logger, name string) {
	logger.Default = base.WithGroup("upload")
	logger.Default.Info("m", "user", name)
}

// A pointer to a grouped logger.
func pointers(base *slog.Logger, name string) {
	grouped := base.WithGroup("upload")
	pointer := &grouped
	(*pointer).Info("m", "user", name)
}

// A forwarder reached through a struct embedding the struct whose logger is grouped.
type wrapper struct {
	*logger.Logger
}

func embeddedForwarder(base *slog.Logger, name string) {
	w := &wrapper{&logger.Logger{Logger: base.WithGroup("upload")}}
	w.Attrs("m", slog.String("user", name))
}

type positionalService struct {
	*slog.Logger // want Logger:"holds a grouped logger"
}

// A struct of another package whose logger that package groups.
func otherPackagesService(name string) {
	s := logger.NewService()
	s.Info("m", "user", name)
}

// A grouped logger held in an interface.
func typeAssertions(base *slog.Logger, name string) {
	var held any = base.WithGroup("upload")
	held.(*slog.Logger).Info("m", "user", name)
}

// Only a []slog.Attr is a group to slog; a []any of attributes is written as an array.
func notAGroup(name string) {
	slog.Info("m", "", []any{slog.String("user", name)})
}
