# remindme

Set a desktop reminder. It writes the text to a .txt file in your Documents folder and fires a notification after the specified time.

## Install

No installer. Just build it:

```bash
go build -o remindme .
```

Or install it as a command with [mkcmd](https://github.com/jacobrinaldi/mkcmd):

```bash
mkcmd remindme
```

## Usage

```
remindme <reminder text> <minutes>
```

### Examples

```bash
remindme take out the trash 30
remindme check the oven 10
remindme call mom 120
```

## What it does

1. Writes your reminder text to `~/Documents/reminder.txt`
2. Sleeps for the specified number of minutes
3. Fires a desktop notification with your reminder text

## Requirements

- Go
- A desktop environment (for the notification)

## Limitations

- Only one reminder at a time (running a second one overwrites the .txt file)
- The process stays alive in the foreground for the full duration — close the terminal and the notification won't fire
- Time is in minutes only (no hours/seconds)
- All of these limits are since im to lazy to make a real tool out of this i just made this for fun

## License

MIT   
