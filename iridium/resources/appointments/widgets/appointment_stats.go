package widgets

import (
	"fmt"

	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

func NewAppointmentStats() *stats.StatsWidgetResolvable {
	var count int64
	database.DB.Model(&databaseModels.Appointment{}).Count(&count)

	var scheduledAppointments int64
	database.DB.Model(&databaseModels.Appointment{}).Where("status = ?", "scheduled").Count(&scheduledAppointments)

	var completedAppointments int64
	database.DB.Model(&databaseModels.Appointment{}).Where("status = ?", "completed").Count(&completedAppointments)
	widget := stats.NewStatsWidgetResolvable("/stats").
		SetStats(
			*stats.NewStatResolvable("appointment_count").SetTitle("Appointment Count").SetDescription(
				fmt.Sprintf(
					"%d", count,
				),
			).SetIcon(icons.CalendarClock),
			*stats.NewStatResolvable("scheduled_appointments").SetTitle("Scheduled Appointments").SetDescription(
				fmt.Sprintf(
					"%d", scheduledAppointments,
				),
			).SetIcon(icons.Clock),
			*stats.NewStatResolvable("completed_appointments").SetTitle("Completed Appointments").SetDescription(
				fmt.Sprintf(
					"%d", completedAppointments,
				),
			).SetIcon(icons.Check),
		)
	return widget
}
