package config

type LogFileConfig struct {
	Enabled          bool   `mapstructure:"enabled" json:"enabled,omitempty" yaml:"enabled,omitempty" toml:"enabled,omitempty"`
	Level            string `mapstructure:"level" json:"level,omitempty" yaml:"level,omitempty" toml:"level,omitempty"`
	Format           string `mapstructure:"format" json:"format,omitempty" yaml:"format,omitempty" toml:"format,omitempty"`
	FilePath         string `mapstructure:"file_path" json:"file_path,omitempty" yaml:"file_path,omitempty" toml:"file_path,omitempty"`
	MaxSizeMb        int    `mapstructure:"max_size_mb" json:"max_size_mb,omitempty" yaml:"max_size_mb,omitempty" toml:"max_size_mb,omitempty"`
	MaxAgeDays       int    `mapstructure:"max_age_days" json:"max_age_days,omitempty" yaml:"max_age_days,omitempty" toml:"max_age_days,omitempty"`
	MaxBackups       int    `mapstructure:"max_backups" json:"max_backups,omitempty" yaml:"max_backups,omitempty" toml:"max_backups,omitempty"`
	BackupsLocalTime bool   `mapstructure:"backups_local_time" json:"backups_local_time,omitempty" yaml:"backups_local_time,omitempty"`
	Compress         bool   `json:"compress,omitempty" yaml:"compress,omitempty" toml:"compress,omitempty" toml:"compress,omitempty"`
}

func NewLogFileConfig(
	enabled bool,
	level string,
	format string,
	filePath string,
	maxSizeMb int,
	maxAgeDays int,
	maxBackups int,
	backupLocalTime bool,
	compress bool,
) *LogFileConfig {
	return &LogFileConfig{
		Enabled:          enabled,
		Level:            level,
		Format:           format,
		FilePath:         filePath,
		MaxSizeMb:        maxSizeMb,
		MaxAgeDays:       maxAgeDays,
		MaxBackups:       maxBackups,
		BackupsLocalTime: backupLocalTime,
		Compress:         compress,
	}
}

func NewDefaultLogFileConfig() *LogFileConfig {
	return NewLogFil
}
