package testhelper

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
)

const slogMCIntro = "    slogMessageCheck_test.go:99: "

// mkSlogMsgAttr constructs an slog Message attr string for the supplied
// value.
func mkSlogMsgAttr(val string) string {
	return slog.MessageKey + `="` + val + `"`
}

// mkSlogAttr constructs an slog attr string for the supplied key and value.
func mkSlogAttr(key, val string) string {
	return key + "=" + val
}

func TestExpSlogMsg(t *testing.T) {
	type keyVal struct {
		key string
		val string
	}

	testCases := []struct {
		ID
		level        slog.Level
		msg          string
		baseContent  []string
		extraContent []keyVal
		attrs        []slog.Attr
	}{
		{
			ID:          MkID("level = Info, with content"),
			level:       slog.LevelInfo,
			msg:         "message",
			baseContent: []string{"hello", "world"},
			extraContent: []keyVal{
				{key: "hello", val: "world"},
			},
			attrs: []slog.Attr{
				slog.Int("intAttr", 42),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			esm := MkExpSlogMsg(tc.level, tc.baseContent...)
			trialContent := tc.baseContent

			esm.AddMsgAttr(tc.msg)
			trialContent = append(trialContent, mkSlogMsgAttr(tc.msg))

			for _, kv := range tc.extraContent {
				esm.AddAttr(kv.key, kv.val)
				trialContent = append(trialContent, mkSlogAttr(kv.key, kv.val))
			}

			for _, a := range tc.attrs {
				esm.AddSlogAttr(a)
				trialContent = append(trialContent, a.String())
			}

			DiffInt(t, tc.IDStr(), "slog level", esm.Level(), tc.level)
			DiffSliceString(t,
				tc.IDStr(), "content",
				esm.MsgShldContain(), trialContent)
			DiffString(t, tc.IDStr(), "splitKey", esm.splitKey(),
				" "+slog.LevelKey+"="+tc.level.String()+" ")
		})
	}
}

func TestCheckExpLogMessages(t *testing.T) {
	type logMsg struct {
		level slog.Level
		msg   string
		attrs []any
	}

	var (
		loggedMsg   = "Hello, World!"
		unloggedMsg = "Not logged"

		loggedAttr   = slog.String("logged", "value")
		unloggedAttr = slog.String("unlogged", "value")
	)

	testLogCommonStart := slogMCIntro + "test: ID\n" +
		slogMCIntro + "\t: an unexpected slog message value was seen:\n"

	testCases := []struct {
		ID

		forceMsg   string
		logMsgs    []logMsg
		expLogMsgs []logMsg

		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID: MkID("1 log message, 1 expected"),
			logMsgs: []logMsg{
				{
					level: slog.LevelInfo,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
			},
			expLogMsgs: []logMsg{
				{
					level: slog.LevelInfo,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
			},
		},
		{
			ID: MkID("1 log message, 1 expected, msg differs"),
			logMsgs: []logMsg{
				{
					level: slog.LevelInfo,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
			},
			expLogMsgs: []logMsg{
				{
					level: slog.LevelInfo,
					msg:   unloggedMsg,
					attrs: []any{loggedAttr},
				},
			},
			expTestLog: testLogCommonStart +
				slogMCIntro + "\t\tmsg=\"" + loggedMsg + "\" logged=value\n" +
				slogMCIntro + "\t: it should contain:\n" +
				slogMCIntro + "\t\tmsg=\"" + unloggedMsg + "\"\n" +
				slogMCIntro + "\t: Parts of the string were missing\n" +
				slogMCIntro + "test: ID: errors found: 1\n",
			expFailed: true,
		},
		{
			ID: MkID("1 log message, 1 expected, attr differs"),
			logMsgs: []logMsg{
				{
					level: slog.LevelInfo,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
			},
			expLogMsgs: []logMsg{
				{
					level: slog.LevelInfo,
					msg:   loggedMsg,
					attrs: []any{unloggedAttr},
				},
			},
			expTestLog: testLogCommonStart +
				slogMCIntro + "\t\tmsg=\"" + loggedMsg + "\" logged=value\n" +
				slogMCIntro + "\t: it should contain:\n" +
				slogMCIntro + "\t\tunlogged=value\n" +
				slogMCIntro + "\t: Parts of the string were missing\n" +
				slogMCIntro + "test: ID: errors found: 1\n",
			expFailed: true,
		},
		{
			ID: MkID("1 log message, 1 expected, level differs"),
			logMsgs: []logMsg{
				{
					level: slog.LevelInfo,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
			},
			expLogMsgs: []logMsg{
				{
					level: slog.LevelError,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
			},
			expTestLog: slogMCIntro + "test: ID\n" +
				slogMCIntro + "\t: unexpected slog Level at message 0\n" +
				slogMCIntro + "\t: the expected slog Level was ERROR\n" +
				slogMCIntro + "\t: message: TIME=Removed level=INFO" +
				" msg=\"" + loggedMsg + "\"" +
				" logged=value\n" +
				slogMCIntro + "\t: bad slog message\n" +
				slogMCIntro + "test: ID: errors found: 1\n",
			expFailed: true,
		},
		{
			ID:       MkID("1 log message no terminal newline, 1 expected"),
			forceMsg: "no newline",
			expLogMsgs: []logMsg{
				{
					level: slog.LevelError,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
			},
			expTestLog: slogMCIntro + "test: ID\n" +
				slogMCIntro +
				"\t: the last log message did not end in a newline\n" +
				slogMCIntro + "\t: messages:\n" +
				"    no newline\n" +
				slogMCIntro + "\t: bad slog messages\n",
			expFailed: true,
		},
		{
			ID: MkID("2 log messages, 1 expected"),
			logMsgs: []logMsg{
				{
					level: slog.LevelInfo,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
			},
			expLogMsgs: []logMsg{
				{
					level: slog.LevelInfo,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
				{
					level: slog.LevelInfo,
					msg:   loggedMsg,
					attrs: []any{loggedAttr},
				},
			},
			expTestLog: slogMCIntro + "test: ID\n" +
				slogMCIntro + "\t: expected number of slog messages: 2\n" +
				slogMCIntro + "\t:   actual number of slog messages: 1\n" +
				slogMCIntro + "\t:                             diff: 1\n" +
				slogMCIntro + "\t: number of slog messages is incorrect\n" +
				slogMCIntro + "test: ID\n" +
				slogMCIntro + "\t: messages:\n" +
				"    TIME=Removed level=INFO" +
				" msg=\"" + loggedMsg + "\"" +
				" logged=value\n" +
				slogMCIntro + "\t: bad slog messages\n",
			expFailed: true,
		},
	}

	removeTime := func(groups []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey && len(groups) == 0 {
			return slog.String("TIME", "Removed")
		}

		return a
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			buf := bytes.Buffer{}
			logger := slog.New(
				slog.NewTextHandler(&buf,
					&slog.HandlerOptions{
						ReplaceAttr: removeTime,
					},
				))

			for _, lm := range tc.logMsgs {
				logger.Log(context.Background(), lm.level, lm.msg, lm.attrs...)
			}

			loggedMessages := buf.String()
			if tc.forceMsg != "" {
				loggedMessages = tc.forceMsg
			}

			esml := MkExpSlogMsgList()

			for _, lm := range tc.expLogMsgs {
				esm := MkExpSlogMsg(lm.level)
				esm.AddMsgAttr(lm.msg)

				for _, a := range lm.attrs {
					esm.AddSlogAttr(a.(slog.Attr))
				}

				(&esml).Add(esm)
			}

			type testCaseWithID struct {
				ID
				ExpSlogMsgList
			}

			tcwid := testCaseWithID{
				ID:             ID{Name: "ID"},
				ExpSlogMsgList: esml,
			}

			CheckExpSlogMessages(mt, loggedMessages, tcwid)

			testLog, testFailed, testFatal := mt.GetMockAll()

			DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()

			CheckExpSlogMessagesWithID(mt, tcwid.IDStr(), loggedMessages, tcwid)

			testLog, testFailed, testFatal = mt.GetMockAll()

			DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()

			CheckSlogMessages(mt, tcwid.IDStr(),
				loggedMessages, esml.ExpSlogMessages()...)

			testLog, testFailed, testFatal = mt.GetMockAll()

			DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}
