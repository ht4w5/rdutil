package domain

// Metadata is stored in "metadata.yaml" in the level directory.
type Metadata struct {
	Artist          string   `yaml:"artist"`
	ArtistURL       string   `yaml:"artist_url"`
	Song            string   `yaml:"song"`
	SongURL         string   `yaml:"song_url"`
	Author          string   `yaml:"author"`
	Color           string   `yaml:"color"`
	Description     string   `yaml:"description"`
	Tags            []string `yaml:"tags"`
	RankMaxMistakes []int    `yaml:"rank_max_mistakes"`
}
