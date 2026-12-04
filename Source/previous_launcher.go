package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed recovery/previous-077.json.gz
var previousLauncherData []byte

//go:embed recovery/previous-079.json.gz
var previousQuarryDischargeData []byte

const (
	launcherV0210RailwayAudioConfigSHA      = "fadb9efa2768b1693f2dc653047baa291ef131c7fa8aa66d4a9a50061581aaa3"
	launcherV0211RailwayAudioConfigSHA      = "f8c16fb125de7a6ddd8796015de36df508965bc3e86cf4c52873533672270f82"
	launcherV0212RailwayAudioConfigSHA      = "5f9efed4a88b1394be1564ccb7ace50ed3119aae11d959ee5318d0a23e52c0fc"
	launcherV0214RailwayAudioConfigSHA      = "3c55de2929eb6561e99804527ce3a9e603027ee86048aded0d4592c77567b910"
	launcherV0215RailwayAudioConfigSHA      = "972d21fe330305612e086c8dfb19bb9564726e9b3b8a6288e64b852b4e69f715"
	launcherV0216RailwayAudioConfigSHA      = "46679eeb6ee481076742bf7af5c5d97e50b780ecfb9b7de6732caa4df407f87d"
	launcherV0217RailwayAudioConfigSHA      = "617cd7a37e6dded18cc116b80713e872f6b75eaa287060d4779a3e80d584df86"
	launcherV0218RailwayAudioConfigSHA      = "4b9e37420f7cfe98bed2de33cede8330b0f16ce45c6bb70cd5c8bf8d68c3d563"
	launcherV0219RailwayAudioConfigSHA      = "486e4d08fe31734ce829824601b17ac26c725df0d52a5bc9d03891cc4fc0a6f8"
	launcherV0220RailwayAudioConfigSHA      = "f3de035478817e8eacf67f24fa811c568f132300d727d53effedb0e563e2e564"
	launcherV0221RailwayAudioConfigSHA      = "3527e60cb0661afa6d6a31bbde653b125d4dc7c8ed2c2b919e7790b592d1733f"
	launcherV0222RailwayAudioConfigSHA      = "0c9d8c667eebd1ef219ca4137c16342008ae34f487302d08a5f87eaced97f8b8"
	launcherV0223RailwayAudioConfigSHA      = "c7c109010c0d4433f4d25ed5a03dcc8ffdf6cca7e3a0586368e0de8b229e7c28"
	launcherV0226RailwayAudioConfigSHA      = "8b34a168daa2ca6850f2fdfd344fcfeb2da0740a6b95ffc7f932583d033bfc25"
	launcherV0228RailwayAudioConfigSHA      = "ea4b050ed66a6625d395165870c866e8f54f018482c165677c61ec57ee67d5e4"
	launcherV0229RailwayAudioConfigSHA      = "aaafdf0e763a09297fcb47960eb7dbb219a22cbf50b45d2f701534d5b1a99c4b"
	launcherV0243RailwayAudioConfigSHA      = "4d4959746e3bc6f9ba2c8ca38407904402e8fd25ff350055818c2b1cd695f631"
	launcherV0246RailwayAudioConfigSHA      = "2e50ba631689d93ece05ba1ae11ec195b34b91ccf6074cfdc10808c13df37bfe"
	launcherV0251RailwayAudioConfigSHA      = "9ca2e33585985333a04d525cc355cb54bfb7373b0a2eaf44dd61e9bee981f5aa"
	launcherV0252RailwayAudioConfigSHA      = "90a44e6ae5746a5596c331e0c434cde7b268c3fa2d587fb85a1e940cde635d5d"
	launcherV0250RailwayAudioConfigSHA      = "72e0b6d181f6cc1896cd51f03bff7ac31461d513d22ea76a038375d25a7cf1f1"
	launcherV0249RailwayAudioConfigSHA      = "25164e1b9031810ea58bc04278639fcc7fd77b54a422339a2d02fb7ed75e2899"
	launcherV0248RailwayAudioConfigSHA      = "d18298ddff99cc6c565f06062c9766f4851a0b8ca26f9963c1063849e85a60a7"
	launcherV0247RailwayAudioConfigSHA      = "dfa0e961405c650ce432b7e8c2f8529a9d9cc49f5ffe3a23e19103d7efae3e9d"
	launcherV0245RailwayAudioConfigSHA      = "c974c0dcd262568d97a1d8d982e199e9e1ad0555f35e323e0bfa15181e25450d"
	launcherV0244RailwayAudioConfigSHA      = "d6645c639ebeb64f7bc8ccabde18887c04a77b85093e9302c619983b792759de"
	launcherV0242RailwayAudioConfigSHA      = "276992855a61aac1b09eb36101ebabe0d1557383b0cc10f4abf6773639a57cb8"
	launcherV0241RailwayAudioConfigSHA      = "7cc27a1df4ded35336be119e34ee0b4a6ab8f700ac2628260a1efdcfc76f61d3"
	launcherV0240RailwayAudioConfigSHA      = "6cfec862e87ee6a02958f32921f6dba68a5c127ea480011f523021e2efa6afdb"
	launcherV0239RailwayAudioConfigSHA      = "f1cae52ccd17da04f37fd384413f81213e66f4d4c7b4421ff50e21551d77d65f"
	launcherV0238RailwayAudioConfigSHA      = "a8a7c4d55aa878a3c72d1a55fc6b71fbffe1728bdc91fcca7c1ea074fe602640"
	launcherV0237RailwayAudioConfigSHA      = "656497b823a0f0a3338da448998b9d82207b4a3eb90f745bd203ee384ec202d8"
	launcherV0236RailwayAudioConfigSHA      = "0bd97e90680ddb1c08efdc5582401bc7b0aad61fc966167caa05facb66d06062"
	launcherV0235RailwayAudioConfigSHA      = "13e37413ad74516c6331048303d081d825d05bbf39b12af25512326332db6f02"
	launcherV0234RailwayAudioConfigSHA      = "26d1c5287894200ea559aa9cc7b2aca8a183a386ec27b4200df2e7b19fb322ad"
	launcherV0233RailwayAudioConfigSHA      = "a031be08b92df65178fcfb65456cfee51a9fc065b34eda590a1e0612efe85bb0"
	launcherV0232RailwayAudioConfigSHA      = "78ee1e11776c43e5ed0fdb774364ee21a3b3e2fc3307460f437e353e0b9497d2"
	launcherV0231RailwayAudioConfigSHA      = "81743e3359280619e5ae09f04871b614e73f2d556e076946be47d8a8cfcc646d"
	launcherV0230RailwayAudioConfigSHA      = "0162fc3fbbf7c4b85c38fb464b915464dffb8525a7d9b78b8b7dbd3f66fea4a1"
	launcherLamboV0214RailwayAudioConfigSHA = "5bf53ed5922882dc7688f4bb5bf2efab5b9692c8ec69de7103211886be81c7a8"
	launcherV0211PaydirtPanelSHA            = "774b08f50434ddd1264240bd6f7de3be42af3516305e323b3dc8e46aaa35e2b3"
	launcherV0234PaydirtPanelSHA            = "f0c5af3f51340dfde86bf18e5db539dc8c220540b5def3e241855cb7f91cc964"
	launcherV0233PaydirtPanelSHA            = "f8cc8897922a2c9993ec5afb3c077c0d8105aec38085d3ad3613e9b857186fae"
	launcherV0221PaydirtPanelSHA            = "71c3dc8c008a8b1fc1aa1b96786522cf24ca4daef5b4a883888de273ff442b6d"
)

var earlierCoupeAudioFiles = map[string][]string{
	"Orange_Road_Coupe/Sound/OrangeCoupeAudio.exe": {
		"69195313ccb9b0378df4d26fbe3db98580157a6699f778d21accf4e5c311a92f",
		"820323eb26f4e661cff1eb8400e05ba8ad9a2dcabb73b91022bd38268a4ddbd0",
	},
	"Orange_Road_Coupe/Sound/Audio/engine_idle.wav": {
		"15df9aa5c514cd89705987c73ef80a6c840caadffa2f3ac64531dfb255972e36",
		"b2e1935bd71f2541fdf61f41296fdd22d486d61a0fe30a0f3b66a3730a3eced7",
	},
	"Orange_Road_Coupe/Sound/Audio/engine_mid.wav": {
		"ec5d0d9500e1b768c7247092fe3641ffa35ad02a1a01eebdcde6b1560c3a0af7",
		"e97281352f07be7cfd416df5743ac300daacce6063bd12d4abb166c4a158ac10",
	},
	"Orange_Road_Coupe/Sound/Audio/engine_high.wav": {
		"90a5d41478843c90290f39da16b30522df0c7f8c7106bc677cc47465dd1f4dc9",
		"a459bb9aa66eb6ee2de8d903a524d1f34247328d216f98a3acb2e0cbc8c00ee0",
	},
	"Orange_Road_Coupe/Sound/Audio/engine_start.wav": {
		"1d91ba18cb2158d85cd43ad5422ed6dd38c7091fa20e2d712b7ccf425504b834",
		"36c12173eeaf1d24c863c58c1fc8349a49564f9f14a04b0b5a224dd803e7c5b8",
	},
	"Orange_Road_Coupe/Sound/Audio/gear_shift.wav": {
		"f864e0814c395c7bbc5fc3d8a4508246efdeb9117e32a931a874dcffcb8af87e",
		"bdb09de133a06a1b95b21886644146527daa49d4f94181ffe792f7bcb7800989",
	},
}

// registerPreviousLauncher lets an exact superseded executable reverse to
// stock using its byte ranges, without its old GLB or companion files.
func (catalog modCatalog) registerPreviousLauncher() error {
	if err := catalog.registerPreviousProfiles(previousLauncherData); err != nil {
		return err
	}
	return catalog.registerPreviousProfiles(previousQuarryDischargeData)
}

func (catalog modCatalog) registerPreviousProfiles(data []byte) error {
	stream, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("read previous launcher profiles: %w", err)
	}
	defer stream.Close()
	var manifest nativeManifest
	if err := json.NewDecoder(stream).Decode(&manifest); err != nil {
		return fmt.Errorf("decode previous launcher profiles: %w", err)
	}
	if manifest.GameVersion != gameVersion || len(manifest.Variants) == 0 {
		return fmt.Errorf("previous launcher profiles failed the integrity check")
	}
	for _, variant := range manifest.Variants {
		patch, err := nativePatchLayout(variant)
		if err != nil {
			return err
		}
		base, known := catalog.patches[patch.inputHash]
		if (patch.inputHash != stockHash && (!known || base.outputSize != patch.inputSize)) || patch.outputHash == "" ||
			!validDigestOrEmpty(patch.outputHash) || patch.outputSize <= patch.inputSize ||
			patch.inputSize <= 0 || patch.insertAt <= 0 || patch.insertAt > patch.inputSize || len(patch.edits) == 0 {
			return fmt.Errorf("invalid previous launcher profile %s", patch.outputHash)
		}
		if _, known := catalog.patches[patch.outputHash]; !known {
			catalog.patches[patch.outputHash] = patch
		}
	}
	return nil
}
