import type { H5MusicConfig } from "../services/h5Api";
import lobbyBackground from "../assets/music/lobby-background.mp3?url";

// The single versioned lobby track is separate from notification sounds.
export const backgroundMusic: H5MusicConfig = {
  mode: "SPECIFIED",
  specifiedMusicID: 1,
  tracks: [{
    id: 1,
    code: "lobby-background",
    nameZh: "大厅背景音乐",
    nameEn: "Lobby Background Music",
    audioUrl: lobbyBackground,
    loop: true,
    volumePercent: 35,
  }],
};
