package state

import (
	"github.com/NightSling/JadeAssistant/internal/config"
)

const HtmlContent = `
<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8" />
  <title>Gemini Settings</title>
  <style>
    :root {
      color-scheme: dark;
    }

    body {
      background-color: #1e1e1e;
      color: #ffffff;
      font-family: sans-serif;
      margin: 20px;
    }

    label {
      display: block;
      margin-top: 15px;
      font-weight: bold;
    }

    .password-container {
      position: relative;
    }

    input, textarea {
      width: 100%;
      padding: 10px;
      margin-top: 5px;
      box-sizing: border-box;
      border: 1px solid #444;
      border-radius: 4px;
      background-color: #2c2c2c;
      color: #ffffff;
    }

    .password-container input {
      padding-right: 40px;
    }

    .toggle-password {
      position: absolute;
      top: 50%;
      right: 10px;
      transform: translateY(-50%);
      cursor: pointer;
      color: #aaa;
      font-size: 1.1em;
    }

    .toggle-password:hover {
      color: #fff;
    }

    textarea {
      height: 100px;
      resize: vertical;
    }

    button {
      margin-top: 25px;
      padding: 10px 15px;
      background-color: #0078d4;
      color: #fff;
      border: none;
      border-radius: 4px;
      font-weight: bold;
      cursor: pointer;
    }

    button:hover {
      background-color: #005fa3;
    }

    h2 {
      margin-bottom: 10px;
    }
  </style>
</head>
<body>
  <h2>Gemini Configuration</h2>

  <label for="apikey">Gemini API Key</label>
  <div class="password-container">
    <input type="password" id="apikey" placeholder="Gemini API Key" />
    <span class="toggle-password" onclick="togglePassword()">H</span>
  </div>

  <label for="transcriber">Transcriber System Prompt</label>
  <textarea id="transcriber" placeholder="Transcriber System Prompt"></textarea>

  <label for="assistant">Assistant System Prompt</label>
  <textarea id="assistant" placeholder="Assistant System Prompt"></textarea>

  <button onclick="save()">Save</button>

  <script>
	function togglePassword() {
	  const input = document.getElementById('apikey');
	  const icon = document.querySelector('.toggle-password');
	  if (input.type === 'password') {
	    input.type = 'text';
	    icon.textContent = 'S'; // open
	  } else {
	    input.type = 'password';
	    icon.textContent = 'H'; // closed
	  }
	}
    function save() {
      const cfg = {
        gemini_api_key: document.getElementById('apikey').value,
        transcriber_system_prompt: document.getElementById('transcriber').value,
        assistant_system_prompt: document.getElementById('assistant').value
      };
      saveConfig(cfg);
    }
  </script>
</body>
</html>
`

type appstate struct {
	config       *config.Config
	fork_running bool
}

type AppStateinterface interface {
	GetConfig() *config.Config
	SetConfig(cfg *config.Config)
	GetForkRunning() bool
	SetForkRunning(running bool) bool
}

func (a *appstate) GetConfig() *config.Config {
	return a.config
}

func (a *appstate) SetConfig(cfg *config.Config) {
	a.config = cfg
}

func (a *appstate) GetForkRunning() bool {
	return a.fork_running
}

func (a *appstate) SetForkRunning(running bool) bool {
	a.fork_running = running
	return a.fork_running
}

func InitializeState(cfg *config.Config) *appstate {

	state := &appstate{
		config:       cfg,
		fork_running: false,
	}

	return state
}
