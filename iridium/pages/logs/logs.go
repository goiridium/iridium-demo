//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=LogView

package logs

import (
	"strings"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/applog"
	"github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-icons/icon/icons"
	iridiumlogs "github.com/goiridium/iridium-logger"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/network/wrapper"
)

// LogView is the page's form model: the file being watched.
type LogView struct {
	File string
}

// NewLogsPage streams the native server's log files with the iridium-logger
// plugin: pick a file and new lines arrive over SSE as the store works. The
// browser build has no filesystem, so it doesn't offer this page.
func NewLogsPage() pages.IPanelPage {
	stream, err := iridiumlogs.NewHandler(iridiumlogs.Config{
		Directories:    []iridiumlogs.DirectorySource{{ID: "logs", Path: applog.Dir()}},
		AllowDownloads: true,
	})
	if err != nil {
		panic(err)
	}
	return PanelFormPage("logs", logsForm()).
		Title("System logs").
		NavLabel("System logs").
		Description("The server's own log files, streamed live by the iridium-logger plugin.").
		NavGroup("Administration").
		NavIcon(icons.Logs).
		NavOrder(2).
		HeaderComponents(preview.Button("logs")).
		Authorize(auth.AllowWhen(func(ctx *ctxpanel.PanelPage) bool { return database.IsAdminContext(ctx) })).
		CustomRoutes(func(mux wrapper.IMux) {
			stream.RegisterRoute(mux, "/stream")
		}).
		ContentSize(enum.PageSize12Xl)
}

func logsForm() *LogViewForm {
	return Form().
		ID("logs-form").
		HideFooter().
		WarnOnUnsavedChanges(false).
		Schema(
			FormSelect("File").
				Label("Log file").
				PrefixIcon(icons.FileText).
				DefaultValue(applog.StoreFile).
				Options([]collections.Pair[string, string]{
					{Key: applog.StoreFile, Value: "Store events"},
					{Key: applog.HTTPFile, Value: "HTTP requests"},
				}).
				// Choosing a file re-renders the viewer, which reconnects to it.
				Live(),
			iridiumlogs.New[LogView]("Viewer", "/admin/logs/stream").
				Directory("logs").
				SourceFn(func(ctx *ctxform.Field[LogView]) (string, error) {
					file, _ := ctx.GetAs[string]("File")
					return file, nil
				}).
				LevelsFn(func(ctx *ctxform.Field[LogView]) ([]string, error) {
					if file, _ := ctx.GetAs[string]("File"); strings.HasPrefix(file, "http") {
						return []string{"DEBUG", "INFO", "WARN", "ERROR"}, nil
					}
					return []string{"DEBUG", "INFO", "WARN"}, nil
				}).
				Download().
				InitialLines(300).
				Label("Output").
				Height("38rem"),
		)
}
