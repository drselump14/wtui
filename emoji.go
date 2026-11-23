package main

import (
	"sort"
	"strings"
)

// emojiShortcodes maps Slack/GitHub-style ":shortcode:" names to the emoji
// they insert while composing. Not exhaustive: it covers the emoji people
// actually type in chat, with common aliases (thumbsup/+1, joy/lol, …).
var emojiShortcodes = map[string]string{
	// smileys
	"smile": "😄", "smiley": "😃", "grinning": "😀", "grin": "😁", "laughing": "😆", "satisfied": "😆",
	"sweat_smile": "😅", "joy": "😂", "lol": "😂", "rofl": "🤣", "slightly_smiling_face": "🙂",
	"upside_down_face": "🙃", "wink": "😉", "blush": "😊", "innocent": "😇", "smiling_face_with_hearts": "🥰",
	"heart_eyes": "😍", "star_struck": "🤩", "kissing_heart": "😘", "kissing": "😗", "relaxed": "☺️",
	"yum": "😋", "stuck_out_tongue": "😛", "stuck_out_tongue_winking_eye": "😜", "zany_face": "🤪",
	"stuck_out_tongue_closed_eyes": "😝", "money_mouth_face": "🤑", "hugs": "🤗", "hugging_face": "🤗",
	"hand_over_mouth": "🤭", "shushing_face": "🤫", "thinking": "🤔", "zipper_mouth_face": "🤐",
	"raised_eyebrow": "🤨", "neutral_face": "😐", "expressionless": "😑", "no_mouth": "😶",
	"smirk": "😏", "unamused": "😒", "roll_eyes": "🙄", "grimacing": "😬", "lying_face": "🤥",
	"relieved": "😌", "pensive": "😔", "sleepy": "😪", "drooling_face": "🤤", "sleeping": "😴",
	"mask": "😷", "face_with_thermometer": "🤒", "nauseated_face": "🤢", "vomiting_face": "🤮",
	"sneezing_face": "🤧", "hot_face": "🥵", "cold_face": "🥶", "woozy_face": "🥴", "dizzy_face": "😵",
	"exploding_head": "🤯", "cowboy_hat_face": "🤠", "partying_face": "🥳", "sunglasses": "😎",
	"nerd_face": "🤓", "monocle_face": "🧐", "confused": "😕", "worried": "😟",
	"slightly_frowning_face": "🙁", "frowning_face": "☹️", "open_mouth": "😮", "hushed": "😯",
	"astonished": "😲", "flushed": "😳", "pleading_face": "🥺", "frowning": "😦", "anguished": "😧",
	"fearful": "😨", "cold_sweat": "😰", "disappointed_relieved": "😥", "cry": "😢", "sob": "😭",
	"scream": "😱", "confounded": "😖", "persevere": "😣", "disappointed": "😞", "sweat": "😓",
	"weary": "😩", "tired_face": "😫", "yawning_face": "🥱", "triumph": "😤", "rage": "😡",
	"pout": "😡", "angry": "😠", "cursing_face": "🤬", "smiling_imp": "😈", "imp": "👿",
	"skull": "💀", "poop": "💩", "hankey": "💩", "clown_face": "🤡", "ghost": "👻", "alien": "👽",
	"robot": "🤖", "see_no_evil": "🙈", "hear_no_evil": "🙉", "speak_no_evil": "🙊",
	"melting_face": "🫠", "saluting_face": "🫡", "face_holding_back_tears": "🥹", "smiling_face_with_tear": "🥲",
	"face_with_peeking_eye": "🫣", "dotted_line_face": "🫥", "face_exhaling": "😮‍💨",

	// hands and people
	"thumbsup": "👍", "+1": "👍", "like": "👍", "thumbsdown": "👎", "-1": "👎", "ok_hand": "👌",
	"pinched_fingers": "🤌", "v": "✌️", "crossed_fingers": "🤞", "love_you_gesture": "🤟",
	"metal": "🤘", "call_me_hand": "🤙", "point_left": "👈", "point_right": "👉", "point_up": "☝️",
	"point_up_2": "👆", "point_down": "👇", "middle_finger": "🖕", "wave": "👋", "raised_hand": "✋",
	"hand": "✋", "raised_back_of_hand": "🤚", "vulcan_salute": "🖖", "fist": "✊", "punch": "👊",
	"facepunch": "👊", "fist_left": "🤛", "fist_right": "🤜", "clap": "👏", "raised_hands": "🙌",
	"open_hands": "👐", "palms_up_together": "🤲", "handshake": "🤝", "pray": "🙏", "writing_hand": "✍️",
	"muscle": "💪", "eyes": "👀", "eye": "👁️", "brain": "🧠", "tongue": "👅", "lips": "👄",
	"heart_hands": "🫶", "shrug": "🤷", "facepalm": "🤦", "bow": "🙇", "raising_hand": "🙋",
	"tipping_hand_person": "💁", "no_good": "🙅", "ok_woman": "🙆", "baby": "👶", "dancer": "💃",
	"man_dancing": "🕺", "runner": "🏃", "walking": "🚶", "family": "👪", "couple": "👫",
	"selfie": "🤳", "nail_care": "💅",

	// hearts and symbols
	"heart": "❤️", "red_heart": "❤️", "orange_heart": "🧡", "yellow_heart": "💛", "green_heart": "💚",
	"blue_heart": "💙", "purple_heart": "💜", "black_heart": "🖤", "white_heart": "🤍",
	"brown_heart": "🤎", "broken_heart": "💔", "two_hearts": "💕", "revolving_hearts": "💞",
	"heartbeat": "💓", "heartpulse": "💗", "sparkling_heart": "💖", "cupid": "💘", "gift_heart": "💝",
	"heart_on_fire": "❤️‍🔥", "kiss": "💋", "100": "💯", "anger": "💢", "boom": "💥", "collision": "💥",
	"dizzy": "💫", "sweat_drops": "💦", "dash": "💨", "zzz": "💤", "speech_balloon": "💬",
	"thought_balloon": "💭", "white_check_mark": "✅", "check": "✔️", "heavy_check_mark": "✔️",
	"x": "❌", "cross_mark": "❌", "negative_squared_cross_mark": "❎", "warning": "⚠️",
	"no_entry": "⛔", "no_entry_sign": "🚫", "question": "❓", "grey_question": "❔",
	"exclamation": "❗", "grey_exclamation": "❕", "bangbang": "‼️", "interrobang": "⁉️",
	"sos": "🆘", "new": "🆕", "free": "🆓", "cool": "🆒", "ok": "🆗", "up": "🆙", "top": "🔝",
	"soon": "🔜", "arrow_right": "➡️", "arrow_left": "⬅️", "arrow_up": "⬆️", "arrow_down": "⬇️",
	"repeat": "🔁", "recycle": "♻️", "infinity": "♾️", "copyright": "©️", "registered": "®️",
	"tm": "™️", "red_circle": "🔴", "green_circle": "🟢", "yellow_circle": "🟡",
	"blue_circle": "🔵", "white_circle": "⚪", "black_circle": "⚫", "star": "⭐", "star2": "🌟",
	"sparkles": "✨", "zap": "⚡", "fire": "🔥", "tada": "🎉", "confetti_ball": "🎊",
	"balloon": "🎈", "gift": "🎁", "trophy": "🏆", "medal": "🏅", "first_place": "🥇",
	"second_place": "🥈", "third_place": "🥉", "dart": "🎯", "crown": "👑", "gem": "💎",
	"bell": "🔔", "no_bell": "🔕", "musical_note": "🎵", "notes": "🎶", "loudspeaker": "📢",
	"mega": "📣", "pushpin": "📌", "round_pushpin": "📍", "paperclip": "📎", "link": "🔗",
	"lock": "🔒", "unlock": "🔓", "key": "🔑", "mag": "🔍", "bulb": "💡", "moneybag": "💰",
	"dollar": "💵", "yen": "💴", "credit_card": "💳", "chart_with_upwards_trend": "📈",
	"chart_with_downwards_trend": "📉", "bar_chart": "📊", "memo": "📝", "pencil": "📝",
	"pencil2": "✏️", "book": "📖", "books": "📚", "calendar": "📅", "date": "📅", "clipboard": "📋",
	"file_folder": "📁", "package": "📦", "email": "📧", "envelope": "✉️", "inbox_tray": "📥",
	"outbox_tray": "📤", "phone": "☎️", "telephone": "☎️", "iphone": "📱", "computer": "💻",
	"keyboard": "⌨️", "camera": "📷", "camera_flash": "📸", "video_camera": "📹", "movie_camera": "🎥",
	"tv": "📺", "hourglass": "⌛", "hourglass_flowing_sand": "⏳", "alarm_clock": "⏰",
	"watch": "⌚", "stopwatch": "⏱️", "wrench": "🔧", "hammer": "🔨", "gear": "⚙️", "tools": "🛠️",
	"bomb": "💣", "pill": "💊", "syringe": "💉", "battery": "🔋", "electric_plug": "🔌",
	"money_with_wings": "💸", "shopping_cart": "🛒", "label": "🏷️", "bookmark": "🔖",
	"rocket": "🚀", "airplane": "✈️", "car": "🚗", "taxi": "🚕", "bus": "🚌", "train": "🚆",
	"bike": "🚲", "ship": "🚢", "house": "🏠", "office": "🏢", "hospital": "🏥", "school": "🏫",
	"construction": "🚧", "checkered_flag": "🏁", "triangular_flag_on_post": "🚩", "jp": "🇯🇵",
	"us": "🇺🇸", "id": "🇮🇩", "white_flag": "🏳️", "rainbow_flag": "🏳️‍🌈",

	// nature and weather
	"sunny": "☀️", "sun": "☀️", "cloud": "☁️", "partly_sunny": "⛅", "rain": "🌧️", "umbrella": "☔",
	"snowflake": "❄️", "snowman": "⛄", "rainbow": "🌈", "ocean": "🌊", "moon": "🌙",
	"crescent_moon": "🌙", "full_moon": "🌕", "earth_asia": "🌏", "globe": "🌍", "mount_fuji": "🗻",
	"volcano": "🌋", "tornado": "🌪️", "thermometer": "🌡️", "droplet": "💧", "seedling": "🌱",
	"herb": "🌿", "four_leaf_clover": "🍀", "cherry_blossom": "🌸", "rose": "🌹", "tulip": "🌷",
	"sunflower": "🌻", "hibiscus": "🌺", "bouquet": "💐", "fallen_leaf": "🍂", "maple_leaf": "🍁",
	"palm_tree": "🌴", "cactus": "🌵", "christmas_tree": "🎄", "evergreen_tree": "🌲",
	"mushroom": "🍄",

	// animals
	"dog": "🐶", "cat": "🐱", "mouse": "🐭", "hamster": "🐹", "rabbit": "🐰", "fox_face": "🦊",
	"bear": "🐻", "panda_face": "🐼", "koala": "🐨", "tiger": "🐯", "lion": "🦁", "cow": "🐮",
	"pig": "🐷", "frog": "🐸", "monkey_face": "🐵", "monkey": "🐒", "chicken": "🐔", "penguin": "🐧",
	"bird": "🐦", "baby_chick": "🐤", "duck": "🦆", "eagle": "🦅", "owl": "🦉", "bat": "🦇",
	"wolf": "🐺", "horse": "🐴", "unicorn": "🦄", "bee": "🐝", "bug": "🐛", "butterfly": "🦋",
	"snail": "🐌", "ladybug": "🐞", "ant": "🐜", "spider": "🕷️", "turtle": "🐢", "snake": "🐍",
	"dragon": "🐉", "dinosaur": "🦖", "t-rex": "🦖", "octopus": "🐙", "squid": "🦑", "crab": "🦀",
	"fish": "🐟", "tropical_fish": "🐠", "dolphin": "🐬", "whale": "🐳", "shark": "🦈",
	"elephant": "🐘", "camel": "🐫", "giraffe": "🦒", "sloth": "🦥", "paw_prints": "🐾",
	"feet": "🐾",

	// food and drink
	"apple": "🍎", "green_apple": "🍏", "banana": "🍌", "watermelon": "🍉", "grapes": "🍇",
	"strawberry": "🍓", "peach": "🍑", "cherries": "🍒", "pineapple": "🍍", "mango": "🥭",
	"lemon": "🍋", "avocado": "🥑", "eggplant": "🍆", "tomato": "🍅", "carrot": "🥕", "corn": "🌽",
	"hot_pepper": "🌶️", "broccoli": "🥦", "bread": "🍞", "croissant": "🥐", "cheese": "🧀",
	"egg": "🥚", "fried_egg": "🍳", "bacon": "🥓", "hamburger": "🍔", "burger": "🍔", "fries": "🍟",
	"pizza": "🍕", "hotdog": "🌭", "sandwich": "🥪", "taco": "🌮", "burrito": "🌯", "ramen": "🍜",
	"spaghetti": "🍝", "sushi": "🍣", "bento": "🍱", "rice": "🍚", "rice_ball": "🍙", "curry": "🍛",
	"oden": "🍢", "dango": "🍡", "dumpling": "🥟", "fried_shrimp": "🍤", "icecream": "🍦",
	"ice_cream": "🍨", "doughnut": "🍩", "cookie": "🍪", "cake": "🍰", "birthday": "🎂",
	"cupcake": "🧁", "chocolate_bar": "🍫", "candy": "🍬", "lollipop": "🍭", "popcorn": "🍿",
	"coffee": "☕", "tea": "🍵", "bubble_tea": "🧋", "beer": "🍺", "beers": "🍻",
	"wine_glass": "🍷", "cocktail": "🍸", "tropical_drink": "🍹", "champagne": "🍾",
	"clinking_glasses": "🥂", "sake": "🍶", "milk_glass": "🥛", "cup_with_straw": "🥤",
	"fork_and_knife": "🍴", "chopsticks": "🥢",

	// activities
	"soccer": "⚽", "basketball": "🏀", "football": "🏈", "baseball": "⚾", "tennis": "🎾",
	"volleyball": "🏐", "golf": "⛳", "ping_pong": "🏓", "badminton": "🏸", "swimmer": "🏊",
	"surfer": "🏄", "ski": "🎿", "video_game": "🎮", "game_die": "🎲", "jigsaw": "🧩",
	"art": "🎨", "guitar": "🎸", "microphone": "🎤", "headphones": "🎧", "musical_keyboard": "🎹",
	"performing_arts": "🎭", "ticket": "🎫", "clapper": "🎬", "fireworks": "🎆", "sparkler": "🎇",
	"jack_o_lantern": "🎃", "santa": "🎅", "gift_wrapped": "🎁",
}

// emojiKeywords lists extra words each emoji can be found by, for when
// the shortcode itself is forgotten: ":happy" finds 😄, ":haha" finds 😂,
// ":love" finds ❤️. Keyed by shortcode; space-separated.
var emojiKeywords = map[string]string{
	"smile":                        "happy glad joy cheerful",
	"grinning":                     "happy smile grin",
	"grin":                         "happy smile teeth",
	"laughing":                     "laugh haha happy xd",
	"sweat_smile":                  "nervous awkward phew relief laugh",
	"joy":                          "laugh haha lol funny tears crying_laughing hilarious wkwk",
	"rofl":                         "laugh haha lmao rolling funny hilarious",
	"slightly_smiling_face":        "smile ok fine",
	"upside_down_face":             "silly sarcasm irony",
	"wink":                         "flirt joke kidding",
	"blush":                        "shy happy smile proud",
	"innocent":                     "angel halo good",
	"smiling_face_with_hearts":     "love adore crush affection",
	"heart_eyes":                   "love crush adore beautiful amazing",
	"star_struck":                  "wow amazing starstruck excited",
	"kissing_heart":                "kiss love muah flirt",
	"yum":                          "tasty delicious food yummy",
	"stuck_out_tongue_winking_eye": "silly crazy joke playful tongue",
	"zany_face":                    "crazy silly goofy wild",
	"money_mouth_face":             "money rich cash",
	"hugs":                         "hug embrace thanks",
	"hand_over_mouth":              "oops giggle secret",
	"shushing_face":                "quiet shh secret silence",
	"thinking":                     "think hmm wonder ponder consider",
	"raised_eyebrow":               "skeptical suspicious doubt hmm",
	"neutral_face":                 "meh indifferent blank",
	"expressionless":               "meh annoyed blank",
	"no_mouth":                     "speechless silent",
	"smirk":                        "smug sly flirt",
	"unamused":                     "meh annoyed unimpressed bored",
	"roll_eyes":                    "eyeroll whatever annoyed",
	"grimacing":                    "awkward yikes cringe eek",
	"lying_face":                   "lie liar pinocchio",
	"relieved":                     "relief calm phew content",
	"pensive":                      "sad sorry regret thoughtful",
	"sleepy":                       "tired sleep",
	"sleeping":                     "sleep tired zzz bed night",
	"mask":                         "sick ill covid virus",
	"face_with_thermometer":        "sick ill fever",
	"nauseated_face":               "sick gross disgusting",
	"vomiting_face":                "puke sick gross barf",
	"hot_face":                     "hot heat sweating",
	"cold_face":                    "cold freezing",
	"woozy_face":                   "drunk dizzy tipsy",
	"exploding_head":               "mindblown shocked mind_blown wow",
	"partying_face":                "party celebrate birthday",
	"sunglasses":                   "cool shades",
	"nerd_face":                    "nerd geek smart glasses",
	"confused":                     "confused huh puzzled",
	"worried":                      "worry nervous concerned",
	"open_mouth":                   "surprised wow shock",
	"astonished":                   "shocked surprised wow omg",
	"flushed":                      "embarrassed blush shocked omg",
	"pleading_face":                "please puppy beg cute",
	"fearful":                      "scared afraid fear",
	"cold_sweat":                   "nervous anxious stress",
	"cry":                          "sad tear crying upset",
	"sob":                          "sad cry crying tears upset bawling",
	"scream":                       "scared horror shock omg",
	"disappointed":                 "sad disappointed down",
	"weary":                        "tired frustrated",
	"tired_face":                   "tired exhausted",
	"yawning_face":                 "yawn bored tired sleepy",
	"triumph":                      "angry frustrated huff",
	"rage":                         "angry mad furious",
	"angry":                        "mad grumpy annoyed",
	"cursing_face":                 "swear angry curse",
	"skull":                        "dead dying lmao rip death",
	"poop":                         "shit crap",
	"clown_face":                   "clown joke fool",
	"see_no_evil":                  "monkey oops shy embarrassed",
	"melting_face":                 "melt embarrassed hot",
	"saluting_face":                "salute respect yes_sir",
	"face_holding_back_tears":      "touched grateful moved emotional",
	"smiling_face_with_tear":       "touched grateful bittersweet",
	"face_exhaling":                "sigh relief exhale",

	"thumbsup":        "ok yes good approve agree like nice",
	"thumbsdown":      "no bad dislike disagree",
	"ok_hand":         "ok perfect fine good",
	"pinched_fingers": "italian what",
	"v":               "peace victory two",
	"crossed_fingers": "luck hope fingers_crossed",
	"metal":           "rock horns",
	"call_me_hand":    "call shaka hang_loose",
	"point_up":        "this above",
	"point_down":      "this below",
	"wave":            "hello hi bye goodbye hey",
	"raised_hand":     "stop high_five hi",
	"fist":            "power solidarity",
	"punch":           "fistbump bro hit",
	"clap":            "applause bravo congrats well_done",
	"raised_hands":    "hooray celebrate yay praise",
	"handshake":       "deal agreement agree",
	"pray":            "please thanks thank_you hope namaste high_five",
	"muscle":          "strong flex strength gym",
	"eyes":            "look see watching",
	"brain":           "smart think",
	"heart_hands":     "love thanks",
	"shrug":           "dunno idk whatever",
	"facepalm":        "ugh doh embarrassed",
	"bow":             "sorry thanks respect gomen",
	"dancer":          "dance party",

	"heart":            "love like red",
	"broken_heart":     "heartbreak sad breakup",
	"two_hearts":       "love",
	"sparkling_heart":  "love",
	"heart_on_fire":    "passion love",
	"kiss":             "lips kiss",
	"100":              "hundred perfect score keep_it_100",
	"boom":             "explosion bang",
	"dizzy":            "star",
	"zzz":              "sleep sleepy tired",
	"white_check_mark": "done yes ok complete tick",
	"heavy_check_mark": "done yes ok tick",
	"x":                "no wrong cancel close",
	"warning":          "caution alert danger",
	"no_entry_sign":    "forbidden prohibited ban",
	"question":         "what huh ask",
	"exclamation":      "important alert",
	"star":             "favorite",
	"sparkles":         "shiny new clean magic",
	"zap":              "lightning fast electric",
	"fire":             "hot lit flame awesome",
	"tada":             "party celebrate congrats congratulations hooray yay",
	"balloon":          "party birthday",
	"gift":             "present birthday",
	"trophy":           "win winner champion award",
	"first_place":      "gold winner",
	"crown":            "king queen royal",
	"gem":              "diamond jewel",
	"bulb":             "idea",
	"moneybag":         "money rich",
	"memo":             "note write",
	"calendar":         "date schedule",
	"email":            "mail",
	"iphone":           "phone mobile",
	"computer":         "laptop pc",
	"camera":           "photo picture",
	"hourglass":        "wait time",
	"alarm_clock":      "alarm wake",
	"wrench":           "fix tool",
	"bomb":             "explode",
	"rocket":           "launch ship fast",
	"airplane":         "flight travel plane",
	"car":              "drive",
	"house":            "home",
	"jp":               "japan",
	"us":               "usa america",
	"id":               "indonesia",
	"sunny":            "weather",
	"rain":             "weather",
	"rainbow":          "pride",
	"moon":             "night",
	"cherry_blossom":   "sakura flower spring",
	"rose":             "flower love",
	"bouquet":          "flowers",
	"dog":              "puppy pet",
	"cat":              "kitty pet",
	"beer":             "drink alcohol",
	"beers":            "cheers drink",
	"clinking_glasses": "cheers toast",
	"champagne":        "celebrate",
	"coffee":           "cafe",
	"birthday":         "cake hbd",
	"cake":             "dessert",
	"pizza":            "food",
	"sushi":            "food",
	"ramen":            "noodles food",
	"video_game":       "game gaming",
	"headphones":       "music",
	"musical_note":     "music song",
}

// emojiCandidate is one shortcode offered in the ":" autocomplete dropdown.
type emojiCandidate struct {
	code  string // shortcode without colons
	emoji string
}

// emojiCandidatesFor returns up to 8 emoji matching query, best first.
// Each shortcode is scored (see scoreEmoji) against its own name, the
// words in it, and its emojiKeywords, with fuzzy and typo-tolerant
// fallbacks so a half-remembered name still finds it. Aliases of the same
// emoji (thumbsup, +1, like) collapse into their best-scoring one.
func emojiCandidatesFor(query string) []emojiCandidate {
	q := strings.ToLower(query)
	type scored struct {
		emojiCandidate
		score int
	}
	best := map[string]scored{}
	for code, e := range emojiShortcodes {
		sc := scoreEmoji(q, code)
		if sc <= 0 {
			continue
		}
		cur, ok := best[e]
		if !ok || sc > cur.score || sc == cur.score && len(code) < len(cur.code) {
			best[e] = scored{emojiCandidate{code, e}, sc}
		}
	}
	all := make([]scored, 0, len(best))
	for _, s := range best {
		all = append(all, s)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		if len(all[i].code) != len(all[j].code) {
			return len(all[i].code) < len(all[j].code)
		}
		return all[i].code < all[j].code
	})
	// Once something matches by name or keyword, the fuzzy guesses below
	// it are just noise ("yes" shouldn't offer roll_eyes).
	if len(all) > 0 && all[0].score >= 600 {
		for i, s := range all {
			if s.score < 500 {
				all = all[:i]
				break
			}
		}
	}
	out := make([]emojiCandidate, 0, 8)
	for _, s := range all {
		out = append(out, s.emojiCandidate)
		if len(out) == 8 {
			break
		}
	}
	return out
}

// scoreEmoji rates how well query q (lowercase) matches shortcode code,
// 0 meaning no match. Tiers, best first: exact name, name prefix, prefix
// of a word in the name ("mouth" in zipper_mouth_face), keyword exact /
// prefix, a typo within edit distance 1 of the name, a name word or a
// keyword ("fier", "thubsup"), substring, then a compact subsequence from a
// word start ("thmup") or a 2-edit typo for longer queries.
func scoreEmoji(q, code string) int {
	switch {
	case code == q:
		return 1000
	case strings.HasPrefix(code, q):
		return 900 - len(code)
	}
	words := strings.Split(code, "_")
	for _, w := range words[1:] {
		if strings.HasPrefix(w, q) {
			return 800 - len(code)
		}
	}
	keywords := strings.Fields(emojiKeywords[code])
	for _, k := range keywords {
		if k == q {
			return 760
		}
	}
	for _, k := range keywords {
		if strings.HasPrefix(k, q) {
			return 700 - len(k)
		}
	}
	if len(q) >= 4 {
		maxDist := 1
		if len(q) >= 6 {
			maxDist = 2
		}
		// Best typo score over the name, its words and its keywords. A
		// typo of the name itself beats one of a keyword, and a matching
		// first letter (rarely the mistyped one) beats a mismatched one.
		best := 0
		for i, term := range append(append([]string{code}, words...), keywords...) {
			d := prefixDistance(q, term)
			if d > maxDist {
				continue
			}
			sc := 520
			if d == 2 {
				sc = 380
			}
			if i <= len(words) {
				sc += 10
			}
			if term[0] == q[0] {
				sc += 15
			}
			best = max(best, sc)
		}
		if best > 0 {
			return best - len(code)
		}
	}
	if strings.Contains(code, q) {
		return 450 - len(code)
	}
	if len(q) >= 3 {
		for i, w := range words {
			// Only from the start of a word, and compact: "thmup" in
			// thumbsup, not "sad" scattered across sandwich.
			if w == "" || w[0] != q[0] {
				continue
			}
			rest := strings.Join(words[i:], "_")
			if gaps, ok := subsequenceGaps(q, rest); ok && gaps <= len(q) {
				return 420 - 15*gaps - len(code)
			}
		}
	}
	return 0
}

// subsequenceGaps reports whether q's characters appear in s in order,
// and how many characters of s were skipped between the first and last
// match (fewer means a tighter, likelier match).
func subsequenceGaps(q, s string) (gaps int, ok bool) {
	j, first := 0, -1
	for i := 0; i < len(s) && j < len(q); i++ {
		if s[i] == q[j] {
			if first < 0 {
				first = i
			}
			j++
			if j == len(q) {
				return i - first + 1 - len(q), true
			}
		}
	}
	return 0, false
}

// prefixDistance is the edit distance (with adjacent transpositions)
// between q and the best-matching prefix of term, so a typo early in a
// long name ("thubms") still counts as close to "thumbsup".
func prefixDistance(q, term string) int {
	best := len(q) + len(term)
	for n := max(len(q)-1, 1); n <= min(len(q)+1, len(term)); n++ {
		best = min(best, editDistance(q, term[:n]))
	}
	return best
}

// editDistance is the optimal-string-alignment distance between a and b:
// insertions, deletions, substitutions and adjacent swaps each cost 1.
func editDistance(a, b string) int {
	prev2 := make([]int, len(b)+1)
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				cur[j] = min(cur[j], prev2[j-2]+1)
			}
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[len(b)]
}

// isShortcodeChar reports whether b can appear in an emoji shortcode.
func isShortcodeChar(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' ||
		b == '_' || b == '+' || b == '-'
}

// shortcodeStart reports whether a ":" at index i of value may open a
// shortcode: it must begin the text or follow whitespace, so "10:30" or
// "http://" never trigger it.
func shortcodeStart(value string, i int) bool {
	return i == 0 || value[i-1] == ' ' || value[i-1] == '\n'
}

// activeEmojiQuery returns the shortcode typed after an in-progress ":"
// at the very end of value, and whether one is active. It needs at least
// two characters, so a lone ":" (or ":)" / ":D") doesn't pop the dropdown.
func activeEmojiQuery(value string) (query string, ok bool) {
	colon := strings.LastIndexByte(value, ':')
	if colon < 0 || !shortcodeStart(value, colon) {
		return "", false
	}
	rest := value[colon+1:]
	if len(rest) < 2 {
		return "", false
	}
	for i := 0; i < len(rest); i++ {
		if !isShortcodeChar(rest[i]) {
			return "", false
		}
	}
	return rest, true
}

// expandTrailingShortcode replaces a complete ":shortcode:" at the very
// end of value with its emoji, reporting whether it did. This lets a
// shortcode typed in full (closing colon and all) turn into the emoji
// without going through the dropdown.
func expandTrailingShortcode(value string) (string, bool) {
	if !strings.HasSuffix(value, ":") {
		return value, false
	}
	body := value[:len(value)-1]
	colon := strings.LastIndexByte(body, ':')
	if colon < 0 || !shortcodeStart(body, colon) {
		return value, false
	}
	e, ok := emojiShortcodes[strings.ToLower(body[colon+1:])]
	if !ok {
		return value, false
	}
	return body[:colon] + e, true
}
