package config

import (
	"log"

	"github.com/spf13/viper"
)

var defaultConfig = &Config{
	Proto: "http",
	Host:  "",
	Port: Port{
		Http:  80,
		Https: 443,
	},
	Cert: Cert{
		Crt: "server.crt",
		Key: "server.key",
	},
	Logger: Logger{
		Level: "info",
		File:  "stdout",
	},
	JWT: JWT{
		SecretKey:            "",
		RefreshTokenDuration: 2678400,
		RevokeTokensOnLogout: true,
	},
	Stun: "stun.l.google.com:19302",
	Turn: Turn{
		TurnAddr: "",
		TurnUser: "",
		TurnCred: "",
	},
	Authentication: "enable",
	Security: Security{
		LoginLockoutDuration: 0,
		LoginMaxFailures:     5,
	},
	Terminal: Terminal{
		MaxSessions: DefaultMaxTerminalSessions,
	},
}

func checkDefaultValue() {
	if !viper.IsSet("terminal.maxSessions") || instance.Terminal.MaxSessions < MinTerminalSessions {
		instance.Terminal.MaxSessions = DefaultMaxTerminalSessions
	}
	storeMaxTerminalSessions(instance.Terminal.MaxSessions)

	if instance.JWT.SecretKey == "" {
		secret, err := loadOrCreateJWTSecret(jwtSecretFile)
		if err != nil {
			log.Printf("failed to persist JWT secret: %s", err)
			secret = generateRandomSecretKey()
		}
		instance.JWT.SecretKey = secret
		instance.JWT.RevokeTokensOnLogout = true
	} else if err := storeJWTSecret(jwtSecretFile, instance.JWT.SecretKey); err != nil {
		// A key from the legacy server.yaml keeps working; the next
		// configuration write clears it from that file.
		log.Printf("failed to migrate JWT secret to %s: %s", jwtSecretFile, err)
	}

	if instance.JWT.RefreshTokenDuration == 0 {
		instance.JWT.RefreshTokenDuration = 2678400
	}

	if instance.Stun == "" {
		instance.Stun = "stun.l.google.com:19302"
	}

	if instance.Authentication == "" {
		instance.Authentication = "enable"
	}

	instance.Hardware = getHardware()
}
