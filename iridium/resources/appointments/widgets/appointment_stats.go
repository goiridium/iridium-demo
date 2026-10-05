package widgets

import (
	"fmt"

	databaseModels "github.com/iridiumgo/iridium-demo/database"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

func NewAppointmentStats() *stats.StatsWidgetResolvable {
	var count int64
	databaseModels.DB.Model(&databaseModels.Appointment{}).Count(&count)

	var scheduledAppointments int64
	databaseModels.DB.Model(&databaseModels.Appointment{}).Where("status = ?", "scheduled").Count(&scheduledAppointments)

	var completedAppointments int64
	databaseModels.DB.Model(&databaseModels.Appointment{}).Where("status = ?", "completed").Count(&completedAppointments)
	widget := stats.NewStatsWidgetResolvable("/stats").
		Stats(
			stats.NewStatResolvable("appointment_count").Title("Appointment Count").Description(
				fmt.Sprintf(
					"%d", count,
				),
			).Icon(icons.CalendarClock),
			stats.NewStatResolvable("scheduled_appointments").Title("Scheduled Appointments").Description(
				fmt.Sprintf(
					"%d", scheduledAppointments,
				),
			).Icon(icons.Clock),
			stats.NewStatResolvable("completed_appointments").Title("Completed Appointments").Description(
				fmt.Sprintf(
					"%d", completedAppointments,
				),
			).Icon(icons.Check),
		)
	return widget
}
