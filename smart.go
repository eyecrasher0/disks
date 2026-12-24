package main

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// num accepts everything smartctl versions use for numbers: JSON numbers,
// numeric strings, null. Anything else is read as zero.
type num float64

func (n *num) UnmarshalJSON(b []byte) error {
	f, err := strconv.ParseFloat(strings.Trim(string(b), `"`), 64)
	if err != nil {
		f = 0
	}
	*n = num(f)
	return nil
}

type ataAttr struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Value      num    `json:"value"`
	WhenFailed string `json:"when_failed"`
	Raw        struct {
		Value num `json:"value"`
	} `json:"raw"`
}

type scsiCounter struct {
	GB          num `json:"gigabytes_processed"`
	Uncorrected num `json:"total_uncorrected_errors"`
}

// smartReport is the part of `smartctl -a -j` output the program uses.
type smartReport struct {
	Smartctl struct {
		Version  []int `json:"version"`
		Messages []struct {
			String   string `json:"string"`
			Severity string `json:"severity"`
		} `json:"messages"`
	} `json:"smartctl"`
	Device struct {
		Name     string `json:"name"`
		Protocol string `json:"protocol"`
	} `json:"device"`
	Model     string `json:"model_name"`
	SCSIModel string `json:"scsi_model_name"`
	Serial    string `json:"serial_number"`
	Firmware  string `json:"firmware_version"`
	Capacity  struct {
		Bytes num `json:"bytes"`
	} `json:"user_capacity"`
	BlockSize   num  `json:"logical_block_size"`
	Rotation    *num `json:"rotation_rate"`
	SmartStatus *struct {
		Passed *bool `json:"passed"`
	} `json:"smart_status"`
	Temperature *struct {
		Current num `json:"current"`
	} `json:"temperature"`
	PowerOn *struct {
		Hours num `json:"hours"`
	} `json:"power_on_time"`
	Cycles    *num `json:"power_cycle_count"`
	Endurance *struct {
		Used num `json:"current_percent"`
	} `json:"endurance_used"`
	ATA *struct {
		Table []ataAttr `json:"table"`
	} `json:"ata_smart_attributes"`
	DevStat struct {
		Pages []struct {
			Number int `json:"number"`
			Table  []struct {
				Offset int `json:"offset"`
				Value  num `json:"value"`
				Flags  struct {
					Valid bool `json:"valid"`
				} `json:"flags"`
			} `json:"table"`
		} `json:"pages"`
	} `json:"ata_device_statistics"`
	NVMe *struct {
		CriticalWarning num  `json:"critical_warning"`
		Spare           *num `json:"available_spare"`
		SpareThreshold  num  `json:"available_spare_threshold"`
		Used            num  `json:"percentage_used"`
		Read            num  `json:"data_units_read"`
		Written         num  `json:"data_units_written"`
		MediaErrors     num  `json:"media_errors"`
	} `json:"nvme_smart_health_information_log"`
	SCSIDefects  *num `json:"scsi_grown_defect_list"`
	SCSICounters *struct {
		Read   scsiCounter `json:"read"`
		Write  scsiCounter `json:"write"`
		Verify scsiCounter `json:"verify"`
	} `json:"scsi_error_counter_log"`
}

func parseReport(b []byte) (*smartReport, error) {
	var r smartReport
	err := json.Unmarshal(b, &r)
	// A field of an unexpected type is skipped; the rest is still decoded.
	var te *json.UnmarshalTypeError
	if err != nil && !errors.As(err, &te) {
		return nil, err
	}
	return &r, nil
}

// devStat returns a valid entry of the ATA device statistics log.
func (r *smartReport) devStat(page, offset int) (float64, bool) {
	for _, p := range r.DevStat.Pages {
		if p.Number != page {
			continue
		}
		for _, e := range p.Table {
			if e.Offset == offset && e.Flags.Valid {
				return float64(e.Value), true
			}
		}
	}
	return 0, false
}

// attr returns the first ATA attribute with this id whose name contains one of
// the words. Vendors reuse ids for unrelated things, so the id is not enough.
func (r *smartReport) attr(id int, words ...string) *ataAttr {
	if r.ATA == nil {
		return nil
	}
	for i := range r.ATA.Table {
		a := &r.ATA.Table[i]
		if a.ID != id {
			continue
		}
		name := strings.ToLower(a.Name)
		for _, w := range words {
			if strings.Contains(name, w) {
				return a
			}
		}
	}
	return nil
}
