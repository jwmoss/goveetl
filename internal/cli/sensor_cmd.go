package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/jwmoss/goveetl/internal/govee"
)

func newDevicesHistoryCommand(rc *runtime) *cobra.Command {
	var (
		limit int
		index int64
	)
	cmd := &cobra.Command{
		Use:   "history <device>:<sku>",
		Short: "Read stored sensor history and compare it with the account's cached reading",
		Long: "Read stored temperature and humidity samples from the account API and put them\n" +
			"next to the cached lastDeviceData entry for the same device.\n\n" +
			"skew_seconds is newest sample time minus the cached lastTime. Zero means Govee\n" +
			"stores the reading under its own sample stamp, not the time it arrived.",
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseDeviceRef(args[0])
			if err != nil {
				return err
			}
			if err := rc.requireToken(); err != nil {
				return err
			}
			app, err := rc.appClient(cmd.Context())
			if err != nil {
				return err
			}
			report, err := buildHistoryReport(cmd.Context(), app, ref, index, limit)
			if err != nil {
				return err
			}
			if rc.out.IsJSON() {
				return rc.out.JSON(report)
			}
			return printHistoryReport(rc, report)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "number of samples to request")
	cmd.Flags().Int64Var(&index, "index", 0, "paging cursor returned by the previous page")
	return cmd
}

// historySample is one stored reading, scaled for display.
type historySample struct {
	Time    int64    `json:"time"`
	TimeISO string   `json:"time_iso"`
	TempC   *float64 `json:"temp_c,omitempty"`
	HumPct  *float64 `json:"hum_pct,omitempty"`
	TemRaw  *int64   `json:"tem_raw,omitempty"`
	HumRaw  *int64   `json:"hum_raw,omitempty"`
}

// historyReport is the `devices history` document. Key names are stable.
type historyReport struct {
	Device         string          `json:"device"`
	Sku            string          `json:"sku"`
	Name           string          `json:"name,omitempty"`
	Index          int64           `json:"index"`
	Count          int             `json:"count"`
	NewestTime     int64           `json:"newest_time,omitempty"`
	NewestTimeISO  string          `json:"newest_time_iso,omitempty"`
	LastTime       int64           `json:"last_time,omitempty"`
	LastTimeISO    string          `json:"last_time_iso,omitempty"`
	SkewSeconds    *int64          `json:"skew_seconds,omitempty"`
	UploadRateMin  int64           `json:"upload_rate_minutes,omitempty"`
	AccountOnline  *bool           `json:"account_online,omitempty"`
	AccountTempC   *float64        `json:"account_temp_c,omitempty"`
	AccountHumPct  *float64        `json:"account_hum_pct,omitempty"`
	AccountBattery *int64          `json:"account_battery,omitempty"`
	AccountError   string          `json:"account_error,omitempty"`
	Samples        []historySample `json:"samples"`
}

func buildHistoryReport(ctx context.Context, app *govee.App, ref deviceRef, index int64, limit int) (*historyReport, error) {
	history, err := app.SensorHistory(ctx, ref.Device, ref.Sku, index, limit)
	if err != nil {
		return nil, err
	}
	report := &historyReport{
		Device:  ref.Device,
		Sku:     ref.Sku,
		Index:   history.Index,
		Count:   len(history.Datas),
		Samples: make([]historySample, 0, len(history.Datas)),
	}
	var newest int64
	for _, sample := range history.Datas {
		if sample.Time > newest {
			newest = sample.Time
		}
		report.Samples = append(report.Samples, historySample{
			Time:    sample.Time,
			TimeISO: millisISO(sample.Time),
			TempC:   centi(sample.Tem),
			HumPct:  centi(sample.Hum),
			TemRaw:  sample.Tem,
			HumRaw:  sample.Hum,
		})
	}
	if newest > 0 {
		report.NewestTime = newest
		report.NewestTimeISO = millisISO(newest)
	}
	cached, err := app.LastData(ctx, ref.Device)
	if err != nil {
		report.AccountError = err.Error()
		return report, nil
	}
	report.Name = cached.Device.DeviceName
	report.AccountOnline = cached.LastData.Online
	report.AccountBattery = cached.LastData.Battery
	report.AccountTempC = centi(cached.LastData.Tem)
	report.AccountHumPct = centi(cached.LastData.Hum)
	if cached.Settings.UploadRate != nil {
		report.UploadRateMin = *cached.Settings.UploadRate
	}
	if cached.LastData.LastTime > 0 {
		report.LastTime = cached.LastData.LastTime
		report.LastTimeISO = millisISO(cached.LastData.LastTime)
		if newest > 0 {
			skew := (newest - cached.LastData.LastTime) / 1000
			report.SkewSeconds = &skew
		}
	}
	return report, nil
}

func printHistoryReport(rc *runtime, report *historyReport) error {
	rc.out.Printf("device:    %s (%s)\n", report.Name, report.Sku)
	rc.out.Printf("samples:   %d\n", report.Count)
	if report.AccountError != "" {
		rc.out.Printf("account:   %s\n", report.AccountError)
	}
	if report.LastTime > 0 {
		rc.out.Printf("account lastTime: %s%s\n", report.LastTimeISO, ageSuffix(report.LastTime))
		if report.AccountOnline != nil {
			rc.out.Printf("account online:   %v\n", *report.AccountOnline)
		}
		if report.AccountTempC != nil {
			rc.out.Printf("account reading:  %.2f C", *report.AccountTempC)
			if report.AccountHumPct != nil {
				rc.out.Printf(" / %.2f %%RH", *report.AccountHumPct)
			}
			if report.AccountBattery != nil {
				rc.out.Printf(" / battery %d%%", *report.AccountBattery)
			}
			rc.out.Printf("\n")
		}
		if report.UploadRateMin > 0 {
			rc.out.Printf("upload rate:      %d min\n", report.UploadRateMin)
		}
	}
	if report.NewestTime > 0 {
		rc.out.Printf("newest sample:    %s%s\n", report.NewestTimeISO, ageSuffix(report.NewestTime))
	}
	if report.SkewSeconds != nil {
		rc.out.Printf("skew:             %ds (newest sample minus account lastTime)\n", *report.SkewSeconds)
	}
	if report.Count == 0 {
		rc.out.Printf("no stored samples for this device\n")
		return nil
	}
	rc.out.Printf("\n%-22s %9s %9s\n", "time", "temp_c", "hum_pct")
	for _, sample := range report.Samples {
		rc.out.Printf("%-22s %9s %9s\n", sample.TimeISO, floatCell(sample.TempC), floatCell(sample.HumPct))
	}
	return nil
}

func floatCell(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%.2f", *v)
}

// centi scales a hundredths integer for display and keeps a zero reading.
func centi(v *int64) *float64 {
	if v == nil {
		return nil
	}
	scaled := float64(*v) / 100
	return &scaled
}

func millisISO(ms int64) string {
	if ms <= 0 {
		return ""
	}
	return time.UnixMilli(ms).UTC().Format(time.RFC3339)
}

// ageSuffix names how old a stamp is, which is the number that shows a dead
// sensor hiding behind a live API.
func ageSuffix(ms int64) string {
	if ms <= 0 {
		return ""
	}
	age := time.Since(time.UnixMilli(ms))
	if age < 0 {
		return " (in the future)"
	}
	switch {
	case age < time.Minute:
		return fmt.Sprintf(" (%ds ago)", int(age.Seconds()))
	case age < time.Hour:
		return fmt.Sprintf(" (%d min ago)", int(age.Minutes()))
	case age < 24*time.Hour:
		return fmt.Sprintf(" (%.1f h ago)", age.Hours())
	default:
		return fmt.Sprintf(" (%.0f days ago)", age.Hours()/24)
	}
}
