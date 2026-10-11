//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=LogView

package logs

import (
	"strings"

	iridiumlogs "github.com/asosick/iridium-logger"
	"github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-demo/iridium/applog"
	"github.com/iridiumgo/iridium-demo/iridium/preview"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// LogView is the page's form model: the file being watched.
type LogView struct {
	File string
}

// NewLogsPage streams the native server's log files with the iridium-logger
// plugin: pick a file and new lines arrive over SSE as the store works. The
// browser build has no filesystem, so it doesn't offer this page.
func NewLogsPage() panelPage.IPanelPage {
	stream, err := iridiumlogs.NewHandler(iridiumlogs.Config{
		Directories:    []iridiumlogs.DirectorySource{{ID: "logs", Path: applog.Dir()}},
		AllowDownloads: true,
	})
	if err != nil {
		panic(err)
	}
	return PanelFormPage("logs", logsForm()).
		Title("System logs").NavigationLabel("System logs").
		Description("The server's own log files, streamed live by the iridium-logger plugin.").
		NavigationGroup("Administration").NavigationIcon(icons.Logs).NavigationOrder(2).
		HeaderComponents(preview.Button("logs")).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool { return database.IsAdminContext(ctx) }).
		CustomRoutes(func(mux wrapper.IMux) {
			stream.RegisterRoute(mux, "/stream")
		}).
		ContentSize(enum.PageSize12Xl)
}

func logsForm() *LogViewForm {
	return Form().
		FEID("logs-form").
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
				SourceFn(func(ctx *ctxForm.Field[LogView]) string {
					file, _ := Get[string](ctx, "File")
					return file
				}).
				LevelsFn(func(ctx *ctxForm.Field[LogView]) []string {
					if file, _ := Get[string](ctx, "File"); strings.HasPrefix(file, "http") {
						return []string{"DEBUG", "INFO", "WARN", "ERROR"}
					}
					return []string{"DEBUG", "INFO", "WARN"}
				}).
				Download().
				InitialLines(300).
				Label("Output").
				Height("38rem"),
		)
}
