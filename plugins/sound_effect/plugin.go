// Package sound_effect provides a plugin that plays sound effects on chat events.
package sound_effect

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"

	gobotsplugin "gobots/internal/plugin"
)

// NewSoundEffectPlugin creates a new sound effect plugin instance.
func NewSoundEffectPlugin() *gobotsplugin.Plugin {
	return &gobotsplugin.Plugin{
		Name:        "sound-effect",
		Version:     "1.0.0",
		Description: "Plays sound effects on chat events (e.g., ding when chat completes)",
		Author:      "gobots team",
		Type:        "internal",
		Hooks: map[gobotsplugin.EventType][]gobotsplugin.HookCallback{
			gobotsplugin.EventChatEnd: {onChatEnd},
		},
	}
}

// onChatEnd plays a sound effect when the chat ends.
func onChatEnd(payload *gobotsplugin.EventPayload) error {
	success, ok := payload.Data["success"].(bool)
	if !ok {
		log.Printf("[sound-effect] Warning: No success data in event payload")
		return nil
	}

	soundName := getSoundName(success)

	if err := playSound(soundName); err != nil {
		log.Printf("[sound-effect] Failed to play sound: %v", err)
		return nil
	}

	log.Printf("[sound-effect] Played %s for chat_end (success=%v)", soundName, success)
	return nil
}

// getSoundName determines which sound to play based on event outcome.
func getSoundName(success bool) string {
	if !success {
		return "error"
	}
	return "ding"
}

// playSound plays a system sound effect.
func playSound(soundName string) error {
	switch runtime.GOOS {
	case "linux":
		return playLinuxSound(soundName)
	case "darwin":
		return playMacOSSound(soundName)
	case "windows":
		return playWindowsSound()
	default:
		log.Printf("[sound-effect] Warning: Sound effect not implemented for OS %s", runtime.GOOS)
		return fmt.Errorf("sound effect not supported on this platform")
	}
}

// playLinuxSound plays a sound on Linux using paplay or aplay.
func playLinuxSound(soundName string) error {
	soundFiles := map[string]string{
		"ding":     "/usr/share/sounds/freedesktop/stereo/complete.oga",
		"error":    "/usr/share/sounds/freedesktop/stereo/dialog-error.oga",
	}

	soundFile, exists := soundFiles[soundName]
	if !exists {
		soundFile = "/usr/share/sounds/freedesktop/stereo/bell.oga"
	}

	cmd := exec.Command("paplay", "-q", soundFile)
	return cmd.Run()
}

// playMacOSSound plays a sound on macOS using afplay.
func playMacOSSound(soundName string) error {
	soundFiles := map[string]string{
		"ding":      "/System/Library/Components/CoreAudio.component/Contents/Resources/Sounds/Basso.aiff",
		"error":     "/System/Library/Components/CoreAudio.component/Contents/Resources/Sounds/Error.aiff",
	}

	soundFile, exists := soundFiles[soundName]
	if !exists {
		soundFile = "/System/Library/Components/CoreAudio.component/Contents/Resources/Sounds/Basso.aiff"
	}

	return exec.Command("afplay", "-n", soundFile).Run()
}

// playWindowsSound plays a simple beep on Windows.
func playWindowsSound() error {
	cmd := exec.Command("powershell", "-Command", 
		"[System.Console]::Beep(800, 200)")
	return cmd.Run()
}
