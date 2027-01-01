package mobile

import "github.com/nsgo-dev/nsgo/core"

// PictureInPicture renders an independent NSGo tree into system Picture in
// Picture on iOS and Android. Ref starts, stops, and dismisses it; deleting
// its scope ends the session. Unsupported platforms call OnState with
// Supported=false.
//
// On iOS, AVKit renders the tree into sample buffers: playback mode accepts
// play, pause and skip commands, while VideoCall mode uses
// AVPictureInPictureVideoCallViewController without playback controls. On
// Android, the detached view tree mounts inside a
// full-window PiP container, scales to fit the PiP window, and exposes Actions
// as native RemoteAction controls reported through OnAction.
type PictureInPicture = core.PictureInPicture

// PictureInPictureState describes support, readiness, transition, activity and errors.
type PictureInPictureState = core.PictureInPictureState

// PictureInPictureAction describes a custom control button shown in Android PiP.
type PictureInPictureAction = core.PictureInPictureAction

// Semantic icon names for PictureInPictureAction.Icon.
const (
	PictureInPictureIconMic       = core.PictureInPictureIconMic
	PictureInPictureIconMicOff    = core.PictureInPictureIconMicOff
	PictureInPictureIconCamera    = core.PictureInPictureIconCamera
	PictureInPictureIconCameraOff = core.PictureInPictureIconCameraOff
	PictureInPictureIconHangup    = core.PictureInPictureIconHangup
	PictureInPictureIconPlay      = core.PictureInPictureIconPlay
	PictureInPictureIconPause     = core.PictureInPictureIconPause
)
