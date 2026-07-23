# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project overview

枭塔外贸远征 — a 2-player co-op card battle game as an Electron desktop app. Two players team up by inviting a friend from the matchmaking page, pick departments, ready up, and battle a boss client through card plays. Satisfaction accumulates to 100 to win; both players' stamina hitting 0 means defeat.

- **Stack:** Vue 3 + Vite + TypeScript (renderer), Electron (desktop shell)
- **UI:** Element Plus
- **State:** Pinia (4 modules: user, room, game, common)
- **Canvas:** PixiJS 7 (rendering layer; GSAP for future animations)
- **Multiplayer:** Socket.IO client (event constants defined; server not yet built)
- **Routing:** Vue Router 4, hash history
- **Styles:** SCSS via sass-embedded; design tokens in `src/style/tokens.scss`

## Commands

```bash
npm run dev       # Start Electron dev mode (HMR + desktop window)
npm run build     # vue-tsc type-check + Vite production build → dist/ + dist-electron/
npm run pack      # Build + electron-builder → .exe installer (output: release/)
```

Type-check without building: `npx vue-tsc --noEmit`

## Architecture

### Electron shell

`electron/main.ts` — 1280×800 window, `setMenuBarVisibility(false)`. Dev loads `localhost:5173`; production loads `dist/index.html`. Built by `vite-plugin-electron` → `dist-electron/main.js`.

### Route flow (11 routes)

```
CG → Login → GameHall → MatchMaking → Battle → Result
       + /achievements  /points  /leaderboard  /skins  /quests
```

- `/cg`, `/login` — `meta.noAuth: true` (no token required)
- All others require `token` in localStorage; missing → redirect `/login`
- LoginPage writes `mock-token-{timestamp}` to localStorage

### Page responsibilities

| Page | What it does |
|------|-------------|
| `CgPage` | Full-screen CG video + skip button → login |
| `LoginPage` | Login/register tabs, mock token to localStorage → GameHall |
| `GameHall` | Top nav (成就/积分/排行榜), left sidebar (FriendPanel), center start button → MatchMaking, right (皮肤/任务) |
| `MatchMaking` | Left: online friends with "+" invite buttons. Right: 2-slot room showing avatar+nickname. "准备" button: disabled when 1 player, active at 2, shows "已准备" after click. When both ready → auto-navigate to Battle (800ms) |
| `BattlePage` | Left: 2 PlayerInfo (stamina bars). Right: boss with satisfaction bar (0→100). Bottom: draw pile + 5 hand cards + discard pile + turn funds display. **playCard()**: spend funds → apply satisfaction/shield → move to discard. **endTurn()**: boss attacks (5-14 dmg, shield deflect) → turn++ → reset funds → draw to 5. Game over overlay on win/lose |
| `ResultPage` | Win/lose header, stats panel (rounds, satisfaction, stamina), points reward (via `user.addPoints()`), return to hall or rematch |
| `Achievements` | Grid of achievement cards (unlocked/locked) from `user.achievements` |
| `PointsPage` | Points total display from `user.points` |
| `Leaderboard` | Ranked list with total/weekly tabs (mock data) |
| `SkinsPage` | Skin shop grid (card backs, themes) |
| `QuestsPage` | Daily/weekly quest list with progress bars |

### MatchMaking invite flow

1. User enters page → auto-joins room as player 1 (self)
2. Clicks "+" on an online friend → friend added to room as player 2 (simulated 600ms delay)
3. "准备" button activates (2/2 players). Click → "已准备", teammate auto-readies 500ms later
4. Both ready → 800ms delay → `router.push('/battle')`

### Pinia stores

| Store | Key fields | Key methods |
|-------|-----------|-------------|
| `user` | `token`, `username`, `friends[]`, `points`, `achievements[]` | `login/register/logout`, `addPoints/loadPoints`, `unlockAchievement`, `addFriend/updateFriendOnline` |
| `room` | `roomCode`, `players[]`, `player1/2Dept`, `player1/2Ready`, `inviteId`, `matchRoomId`, `isHost` | `syncPlayers`, `selectDept`, `toggleReady`, `sendInvite/receiveInvite/acceptInvite/declineInvite`, `leaveRoom` |
| `game` | `satisfaction`(0→100), `player1/2Stamina`(100 each), `turnFunds`(3), `currentTurnFunds`, `pointsEarned`, `deck/hand/discardPile`, `shield`, `bossTarget/Debuff`, `comboActive`, `isVictory/GameOver` | `startTurn`(reset funds), `spendFunds(amount)`, `addSatisfaction(amount, combo)`, `damagePlayer(idx, amount)`, `resetGame` |
| `common` | `cgPlaying`, `dialogVisible/Type/Message`, `loadingVisible` | `showDialog(type, msg)`, `hideDialog`, `showLoading/hideLoading` |

### Battle mechanics

- **Satisfaction**: starts at 0, playing attack cards adds to it. Reach 100 = victory. Combo (future) doubles gain.
- **Stamina**: both players start at 100. Boss attacks one player each turn (5-14 dmg). Both hit 0 = loss.
- **Funds**: 3 per turn, shared pool, does not carry over. Cards cost 0-3 funds.
- **Shield**: defend cards add shield that deflects boss damage. Shown on boss card.
- **Turn cycle**: draw to 5 → P1 plays → (optional switch P2) → end turn → boss attacks → next turn
- **Victory reward**: `calcPointsFromSatisfaction(satisfaction)` = satisfaction + 50 bonus if 100

### Key components

| Component | Purpose |
|-----------|---------|
| `CardItem` | Displays card: cost, name, type tag (attack/defend/draw/consume), effect values (satisfaction/shield). Emits `@play` on click. Disabled state when cost > funds. |
| `PlayerInfo` | Dept icon + stamina value + progress bar. Red when ≤20, yellow ≤50. |
| `ResourceBar` | Top bar in BattlePage: funds, P1/P2 stamina, satisfaction progress bar. |
| `FriendPanel` | Expandable sidebar panel showing online/offline friends. |
| `OwlDialog` | Global modal (tip/confirm/warning), Teleported to body. |
| `PixiGame` | PixiJS Application wrapper with 3 Container layers (shop/battle/overlay). |
| `CountDown` | 5-min countdown, red pulse below 30s, emits `@timeout`. |

### Socket.IO events (utils/socket.ts)

Four event groups defined as const:
- `ROOM_EVENTS` — `room:create`, `room:join`, `room:playerJoin`, `room:playerLeave`
- `GAME_EVENTS` — `game:playCard`, `game:shopBuy`, `game:bossAction`, `game:shieldChange`, `game:syncState`
- `RESULT_EVENTS` — `result:gameOver`, `result:replayData`
- `MATCH_EVENTS` — `match:invite`, `match:invited`, `match:accept`, `match:decline`, `match:cancelled`, `match:matched`

Singleton pattern: `connectSocket(url)` / `getSocket()` / `disconnectSocket()`.

### Utility modules

| File | Purpose |
|------|---------|
| `utils/cardData.ts` | `Card` interface + 18 card data entries (target 52) + `getCardsByDept()` / `getCardById()` |
| `utils/gameCalc.ts` | `calcSatisfactionChange`, `calcShieldDeflect`, `checkWinCondition`, `calcPointsFromSatisfaction`, `getTurnFunds()` |
| `utils/randomTool.ts` | `shuffle(arr)`, `randomDept()`, `randomTarget()` (P1/P2) |
| `utils/socket.ts` | Socket.IO client singleton + 17 event constants (4 groups) |
| `utils/iconMap.ts` | Semantic icon mapping (emoji → Element Plus icon components), `getIcon()` / `getSkinIcon()` |

### CSS system

- Design tokens in `tokens.scss`: `--color-bg-base`, `--color-accent`, `--card-width/height`, etc. (Swiss spa aesthetic)
- `element-overrides.scss`: Element Plus theme mapped to design tokens
- `responsive.scss`: breakpoint mixins (mobile/tablet/desktop)
- `global.scss`: reset, `#app` full-height, `cardFlipIn`/`cardShake`/`fadeIn`/`slideUp` keyframes, `.owl-overlay`/`.owl-dialog` base styles

## Key constraints

- All assets local (`src/assets/`), no CDN URLs. Card images by department subfolder.
- `@` → `src/` alias (vite.config.ts + tsconfig.app.json)
- Two-window Electron testing for local multiplayer
- Game replay → IndexedDB (not yet implemented)

## TODO

- 34 more card data entries in `utils/cardData.ts` (18/52)
- All static assets (card/boss/UI images — CG video done)
- PixiJS animation logic for card play effects
- Socket.IO server implementation
- IndexedDB match replay
