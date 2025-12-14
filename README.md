# MCQ Backlight Utility

A Go utility that monitors your clipboard for multiple choice questions and uses your keyboard backlight to indicate the correct answer.

## Features

- 📋 **Clipboard Monitoring**: Automatically detects when you copy text
- 🤖 **AI-Powered MCQ Detection**: Uses Claude AI to identify multiple choice questions and determine correct answers
- 💡 **Visual Feedback**: Controls keyboard backlight to indicate the answer:
  - **Answer A**: Full brightness
  - **Answer B**: Breathing/pulsing pattern (3 pulses)
  - **Answer C**: Medium brightness (66%)
  - **Answer D**: Low brightness (33%)

## Prerequisites

- Go 1.21 or later
- Linux system with keyboard backlight support (or screen backlight as fallback)
- Anthropic API key (get one at https://console.anthropic.com/)
- X11 clipboard support (xclip or xsel installed)

## Installation

1. Clone the repository:
```bash
git clone https://github.com/sphen11/golang-lorca.git
cd golang-lorca
```

2. Install dependencies:
```bash
go mod download
```

3. Create a `.env` file with your API key:
```bash
cp .env.example .env
# Edit .env and add your ANTHROPIC_API_KEY
```

4. Build the utility:
```bash
go build -o mcq-backlight
```

## Usage

### Running the utility

```bash
# With .env file
./mcq-backlight

# Or with environment variable
ANTHROPIC_API_KEY=your_key_here ./mcq-backlight
```

**Note**: You may need to run with `sudo` if your user doesn't have permission to control the keyboard backlight:

```bash
sudo -E ./mcq-backlight
```

### Granting Backlight Permissions (Recommended)

Instead of using `sudo`, you can grant your user permission to control the backlight:

1. Create a udev rule:
```bash
sudo nano /etc/udev/rules.d/90-backlight.rules
```

2. Add this line (replace `USERNAME` with your username):
```
ACTION=="add", SUBSYSTEM=="leds", RUN+="/bin/chmod 666 /sys/class/leds/*/brightness"
```

3. Reload udev rules:
```bash
sudo udevadm control --reload-rules
sudo udevadm trigger
```

### How to Use

1. Start the utility
2. Copy any text containing a multiple choice question
3. The utility will:
   - Analyze the text using Claude AI
   - Determine if it's an MCQ
   - Display the correct answer in the terminal
   - Change your keyboard backlight to indicate the answer

### Example

Copy this text:
```
What is the capital of France?
A) London
B) Paris
C) Berlin
D) Madrid
```

The utility will:
- Detect it's an MCQ
- Identify "B" as the correct answer
- Display the answer in the terminal
- Make your keyboard backlight pulse (breathing pattern) to indicate Answer B

## Configuration

### Environment Variables

- `ANTHROPIC_API_KEY` (required): Your Anthropic API key

### Backlight Detection

The utility automatically searches for keyboard backlight devices in:
- `/sys/class/leds/*/brightness` (keyboard backlights)
- `/sys/devices/platform/*/leds/*/brightness` (platform keyboard backlights)
- `/sys/class/backlight/intel_backlight/brightness` (screen backlight fallback)

## Troubleshooting

### "No backlight devices found"
- Your system may not have keyboard backlight support
- The utility will fall back to screen backlight if available
- Check `/sys/class/leds/` and `/sys/class/backlight/` for available devices

### "Permission denied" errors
- Run with `sudo -E ./mcq-backlight`
- Or set up udev rules (see above)

### "ANTHROPIC_API_KEY environment variable is required"
- Make sure you have a `.env` file with your API key
- Or export the variable: `export ANTHROPIC_API_KEY=your_key_here`

### Clipboard not working
- Install xclip: `sudo apt-get install xclip`
- Or install xsel: `sudo apt-get install xsel`

## Development

### Project Structure

```
.
├── main.go              # Entry point and clipboard monitoring
├── mcq_detector.go      # Claude API integration for MCQ detection
├── backlight.go         # Keyboard backlight control
├── go.mod               # Go module dependencies
├── .env.example         # Example environment configuration
└── README.md            # This file
```

### Building from Source

```bash
go build -o mcq-backlight
```

### Running Tests

```bash
go test ./...
```

## License

MIT License - feel free to use and modify as needed.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Disclaimer

This utility is for educational purposes. Always verify answers independently, especially for important tests or assessments. The AI may occasionally make mistakes.
