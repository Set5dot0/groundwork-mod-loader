package main

const (
	launcherV0279RailwayAudioConfigSHA = "b960f38aca9b7459ebc4fe0e11b40f22d0d21b8b3717beffccd887d29169e3ac"
	launcherV0277RailwayAudioWorkerSHA = "d7f4fb66aacb5ed4f4fc141c53928e26d814f25469b48f74c832ab9578a7be44"
	launcherV0277RailwayAudioConfigSHA = "669938a84c5223e9b57f10ee3522496297248bee54181f14c0ff69bce83e4048"
	launcherV0268RailwayAudioWorkerSHA = "85323c947038eba5d0bb8781e3e78952e8c524816403c09e6c902dfeec88b969"
	launcherV0265RailwaySteamIdleSHA   = "410e0922ca3ac9d45eedbe0fde632c93cea4c12f87dbffffc4ea0f55604c8a88"
	launcherV0258RailwayAudioWorkerSHA = "4e3786100778d0f83702eef267c9baab09541634cb2a2789254ceca7690710d2"
	launcherV0259RailwayAudioWorkerSHA = "7382b1667af7f0db9d9850a59d96bfe910bef06144a3821cd2158794c980aee7"
	launcherV0260RailwayAudioWorkerSHA = "b0268d6fd113a8ddcb49f0c85711638584ce0474078b8c8c0a989d76506a9843"
	railwayAudioWorkerSHA256           = "aca74426640d40ecc92a294e830de5d16e9f59c763303a52cc3646260b3aa2c7"
	railwayAudioManifestSHA256         = "d1c03c35527fcc9720718c22c313c60978a583fe28fe80ca2b1aca0bdcb08478"
	launcherV0256RailwayAudioWorkerSHA = "7df7007e1eb0b2bec72742a9b5595b1b51eed51fd58bf3362af7a66fed0c6fff"
)

// Allow the next sound set to replace the original bundled samples and still
// recognize them when cleaning a prior installation.
var earlierRailwayWAVFiles = map[string]string{
	railwayAudioDir + "RailwaySounds/brake.wav":         "b1b6d9b4327d6c65b145440e82ec2b405f984efe6a963c74d37a41e7165f90a5",
	railwayAudioDir + "RailwaySounds/exhaust_chuff.wav": "7339364b3cc9ae4cee4a0ccaecb2590ccfbe4516b80f59ec38a4df1c9f1d30e2",
	railwayAudioDir + "RailwaySounds/rail_clack.wav":    "b2eae8c5276b0117f9e5eded3d814eb8f8f39e3fd8bcb72181dd2bffe2980a92",
	railwayAudioDir + "RailwaySounds/rolling_loop.wav":  "83f110c503d769a32f534ebb2efd406b6b6d6e914becaffa2756ff0ec9c0a893",
	railwayAudioDir + "RailwaySounds/steam_idle.wav":    "48b3f026774d153944abc921121632e12ae24ca0d478f569926d61ad829570df",
	railwayAudioDir + "RailwaySounds/whistle.wav":       "ca1c916e93dc2a2b87a4cf50d9c3f4ba9f89f37c1451bd2f59e4d7dc4e0414c4",
}
