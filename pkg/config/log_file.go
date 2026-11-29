package config

type LogFileConfig struct {
	Enabled          bool   `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`
	Filename         string `mapstructure:"filename" json:"filename,omitempty" yaml:"filename,omitempty" toml:"filename,omitempty"`
	MaxSizeMb        int    `mapstructure:"max_size_mb" json:"max_size_mb,omitempty" yaml:"max_size_mb,omitempty" toml:"max_size_mb,omitempty"`
	MaxAgeDays       int    `mapstructure:"max_age_days" json:"max_age_days,omitempty" yaml:"max_age_days,omitempty" toml:"max_age_days,omitempty"`
	MaxBackups       int    `mapstructure:"max_backups" json:"max_backups,omitempty" yaml:"max_backups,omitempty" toml:"max_backups,omitempty"`
	BackupsLocalTime bool   `mapstructure:"backups_local_time" json:"backups_local_time,omitempty" yaml:"backups_local_time,omitempty"`
	Compress         bool   `json:"compress,omitempty" yaml:"compress,omitempty" toml:"compress,omitempty" toml:"compress,omitempty"`
}
