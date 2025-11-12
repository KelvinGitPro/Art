# 🎨 Art Decoder

A **Go command-line tool** that converts encoded ASCII patterns into text-based art — and vice versa.  
Built to help artists like *Chris* easily generate or compress repetitive text-based images.

---

## 🧠 What It Does

| Mode | Description |
|------|--------------|
| **Decode** | Expands encoded patterns like `[5 #]` → `#####` |
| **Encode** | Compresses ASCII art into compact encoded form |
| **Multi-line Decode** | Decodes multiple lines from a file |
| **Smart Encode** | Detects and compresses repeating patterns like  -_-_-_ → [5 -_] |
| **Beautify** | Displays decoded art with a framed “gallery” style |
| **File Output** | Saves your output to a text file |

---

## 🚀 Usage

### 🔹 Basic Decode
```bash
go run . "[5 #][5 -_]-[5 #]"

Output:
#####-_-_-_-_-_-#####



🔹 Decode From File
go run . --multiline sample.encoded

Output:
:) ^‿^



🔹 Encode Text-Based Art
go run . --encode sample.art

Output:
[5 #]-_-_-_-_-_-[5 #]
[3 @][3 _][2 @]



🔹 Smart Encode Mode (Pattern-Aware)
go run . --encode --smart-encode sample.art

Output:
[5 #][5 -_]-[5 #]
[3 @][3 _][2 @]



🔹 Beautify (Gallery Mode 🖼️)
go run . --beautify --multiline sample.encoded

Output:
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
🖼️  Art Gallery
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
:) ^‿^ 
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━



🔹 Save Output to a File (result.txt)
go run . --beautify --out result.txt --multiline sample.encoded



⚠️ Error Handling

If your encoded string is malformed, you’ll see:

Error

Examples of invalid inputs:

[ten #]
[5#]
[5 ]
[2 ## #]
[5 #][5 -_]-[5 #



🧪 Testing With Provided Resources

You can test your decoder using the provided resources:
go run . --multiline kood.encoded.txt
go run . --multiline lion.encoded.txt

To test encoding:
go run . --encode lion.encoded.txt



✨ Bonus Features Implemented

✅ Smart pattern detection
✅ File output flag (--out)
✅ Multi-line support
✅ Beautify (gallery frame) mode



🛠️ Flags Summary
Flag	Description
--multiline	Decode multiple lines from file
--encode	Encode ASCII art file
--smart-encode	Pattern-aware encoder
--out filename.txt (result.txt) Write output to a file
--beautify	Display output with framing



📚 Example Input Files
sample.encoded
:) ^‿^

sample.art
#####-_-_-_-_-_-#####
@@@___@@



💡 What You’ll Learn

Encoding & decoding logic

Parsing functional arguments

Command-line argument handling in Go

File input/output management

Error handling and validation


🧑‍💻 Author
Kelvin Ufiobor
KOOD/SISU Go programming projects.