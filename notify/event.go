package notify

// Snapshot is the notification_events.snapshot payload written by the finding transaction and read by delivery and filtering. Store event-time values because findings can later change name, severity, or status; this also avoids joins while rendering.
type Snapshot struct {
	// Event kind: finding_created or finding_status_changed.
	Kind      string  `json:"kind"`
	FindingID int64   `json:"finding_id"`
	TaskID    int64   `json:"task_id"`
	VulnClass string  `json:"vulnclass"`
	Name      string  `json:"name"`
	Severity  string  `json:"severity"`
	Summary   string  `json:"summary"`
	AssetIDs  []int64 `json:"asset_ids"`
	// Present only for finding_status_changed.
	FromStatus string `json:"from_status,omitempty"`
	ToStatus   string `json:"to_status,omitempty"`
}

type Item struct {
	FindingID int64
	Name      string
	VulnClass string
	Severity  string
	Summary   string
	// Assets contains display names resolved by the server; this package does not query the database.
	Assets []string
	// DetailURL is omitted when public_base_url is not configured.
	DetailURL string

	FromStatus string
	ToStatus   string
}

// IsStatusChange identifies a status transition event.
func (i Item) IsStatusChange() bool { return i.FromStatus != "" || i.ToStatus != "" }

// Title prefers the name, then the vulnerability class, then a nonempty placeholder.
func (i Item) Title() string {
	if i.Name != "" {
		return i.Name
	}
	if i.VulnClass != "" {
		return i.VulnClass
	}
	return "(Unnamed vulnerability)"
}

type Message struct {
	// Single sends contain one item; digest sends contain a nonempty batch.
	Items []Item
	// Batch enables digest titles, time windows, and counts.
	Batch bool

	WindowMinutes int
	// HomeURL links to the platform dashboard; empty omits the link.
	HomeURL string
}
