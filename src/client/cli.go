package client

import (
	"bufio"
	"bytes"
	"errors"
	utils "github.com/bbernhard/signal-cli-rest-api/utils"
	log "github.com/sirupsen/logrus"
	"os/exec"
	"strings"
	"time"
)

type CliClient struct {
	signalCliMode      SignalCliMode
	signalCliApiConfig *utils.SignalCliApiConfig
}

func NewCliClient(signalCliMode SignalCliMode, signalCliApiConfig *utils.SignalCliApiConfig) *CliClient {
	return &CliClient{
		signalCliMode:      signalCliMode,
		signalCliApiConfig: signalCliApiConfig,
	}
}

func stripInfoAndWarnMessages(input string) (string, string, string) {
	output := ""
	infoMessages := ""
	warnMessages := ""
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "INFO") {
			if infoMessages != "" {
				infoMessages += "\n"
			}
			infoMessages += line
		} else if strings.HasPrefix(line, "WARN") {
			if warnMessages != "" {
				warnMessages += "\n"
			}
			warnMessages += line
		} else {
			if output != "" {
				output += "\n"
			}
			output += line
		}
	}
	return output, infoMessages, warnMessages
}

func (s *CliClient) Execute(wait bool, args []string, stdin string) (string, error) {
	signalCliBinary := ""
	if s.signalCliMode == Normal {
		signalCliBinary = "signal-cli"
	} else if s.signalCliMode == Native {
		signalCliBinary = "signal-cli-native"
	} else {
		return "", errors.New("Invalid signal-cli mode")
	}

	//check if args contain number
	trustModeStr := ""
	for i, arg := range args {
		if (arg == "-a" || arg == "--account") && (((i + 1) < len(args)) && (utils.IsPhoneNumber(args[i+1]))) {
			number := args[i+1]
			trustMode, err := s.signalCliApiConfig.GetTrustModeForNumber(number)
			if err == nil {
				trustModeStr, err = utils.TrustModeToString(trustMode)
				if err != nil {
					trustModeStr = ""
					log.Error("Invalid trust mode: ", trustModeStr)
				}
			}
			break
		}
	}

	if trustModeStr != "" {
		args = append([]string{"--trust-new-identities", trustModeStr}, args...)
	}

	log.Debug("Executing signal-cli command")

	cmdTimeout, err := utils.GetIntEnv("SIGNAL_CLI_CMD_TIMEOUT", 120)
	if err != nil {
		log.Error("Env variable 'SIGNAL_CLI_CMD_TIMEOUT' contains an invalid timeout...falling back to default timeout (120 seconds)")
		cmdTimeout = 120
	}

	cmd := exec.Command(signalCliBinary, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	if wait {
		var stdoutBuffer bytes.Buffer
		var stderrBuffer bytes.Buffer
		cmd.Stdout = &stdoutBuffer
		cmd.Stderr = &stderrBuffer

		err := cmd.Start()
		if err != nil {
			return "", err
		}

		done := make(chan error, 1)
		go func() {
			done <- cmd.Wait()
		}()
		select {
		case <-time.After(time.Duration(cmdTimeout) * time.Second):
			err := cmd.Process.Kill()
			if err != nil {
				return "", err
			}
			return "", errors.New("process killed as timeout reached")
		case err := <-done:
			if err != nil {
				combinedOutput := stdoutBuffer.String() + stderrBuffer.String()
				log.WithField("exit_code", cmd.ProcessState.ExitCode()).Debug("signal-cli command failed")
				return "", errors.New(combinedOutput)
			}
		}

		combinedOutput := stdoutBuffer.String() + stderrBuffer.String()
		log.Debug("signal-cli command completed")
		strippedOutput, infoMessages, warnMessages := stripInfoAndWarnMessages(combinedOutput)
		if infoMessages != "" {
			log.Info("signal-cli reported informational output")
		}

		if warnMessages != "" {
			log.Warn("signal-cli reported warning output")
		}

		return strippedOutput, nil
	} else {
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return "", err
		}
		cmd.Start()
		buf := bufio.NewReader(stdout) // Notice that this is not in a loop
		line, _, _ := buf.ReadLine()
		return string(line), nil
	}
}
