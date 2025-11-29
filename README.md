# SLED (Simple Language EDitor)

SLED is a lightweight toy editor intended for use alongside [slang](https://github.com/damonswayn/slang).

# Usage

### Start SLED and edit a file

```shell
$ sled <filename.sl>
```

### Basic Commands

- **Arrow Keys** - Move the cursor around the text.
- **Backspace** - Remove characters.
- **Enter** - Insert a new line.
- **Ctrl+s** - Save the current file.
- **Ctrl+q** - Quit SLED.
- **Ctrl+o** - Open a file in a new buffer.
- **Ctrl+n** - Create a new file and open it in a new buffer.
- **Ctrl+b** - Switch between buffers
- **Ctrl+w** - Close the current buffer.
- **Ctrl+r** - Run the current file through the slang interpreter (requires slang installed in your `$PATH`).
