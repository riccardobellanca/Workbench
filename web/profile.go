package web

// Profile è il contenuto del portfolio, letto da content/profile.json.
// Per aggiornare il sito basta modificare il JSON: la pagina si adatta.
type Profile struct {
	Name struct {
		First string `json:"first"`
		Last  string `json:"last"`
	} `json:"name"`
	Role     string `json:"role"`
	Location string `json:"location"`
	Status   string `json:"status"`
	Tagline  string `json:"tagline"`

	About      string     `json:"about"`
	Focus      []string   `json:"focus"`
	LookingFor string     `json:"lookingFor"`
	Languages  []Language `json:"languages"`

	Now        Job          `json:"now"`
	Projects   []Project    `json:"projects"`
	InProgress []Project    `json:"inProgress"`
	Papers     []Paper      `json:"papers"`
	Stack      []StackGroup `json:"stack"`
	Education  []Degree     `json:"education"`
	Contact    Contact      `json:"contact"`
}

type Language struct {
	Name  string `json:"name"`
	Level string `json:"level"`
}

type Job struct {
	Title   string `json:"title"`
	Company string `json:"company"`
	Client  string `json:"client"`
	Since   string `json:"since"`
	Summary string `json:"summary"`
}

type Project struct {
	Title       string   `json:"title"`
	Year        string   `json:"year"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Repo        string   `json:"repo"` // "utente/repo" su GitHub
}

type Paper struct {
	Title   string `json:"title"`
	Year    string `json:"year"`
	Summary string `json:"summary"`
	Venue   string `json:"venue"`
	Repo    string `json:"repo"`
}

type StackGroup struct {
	Label string   `json:"label"`
	Items []string `json:"items"`
}

type Degree struct {
	Degree string `json:"degree"`
	Track  string `json:"track"`
	School string `json:"school"`
	Period string `json:"period"`
	Grade  string `json:"grade"`
}

type Contact struct {
	Email    string `json:"email"`
	GitHub   string `json:"github"`
	LinkedIn string `json:"linkedin"`
}
