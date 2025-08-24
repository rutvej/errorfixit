import React, { useState } from "react";
import "./styles.css";

export default function Settings({ githubToken, setGithubToken, jiraToken, setJiraToken, prompt, setPrompt, saveSettings, loading }) {
  return (
    <div className="card settings-card">
      <h3>Settings</h3>

      <div className="form-group">
        <label>GitHub Token</label>
        <input
          type="text"
          placeholder="Personal access token"
          value={githubToken}
          onChange={(e) => setGithubToken(e.target.value)}
        />
      </div>

      <div className="form-group">
        <label>Jira Token</label>
        <input
          type="text"
          placeholder="Jira API token"
          value={jiraToken}
          onChange={(e) => setJiraToken(e.target.value)}
        />
      </div>

      <div className="form-group">
        <label>Prompt Customization</label>
        <textarea
          value={prompt}
          onChange={(e) => setPrompt(e.target.value)}
          rows={6}
        />
      </div>

      <div className="form-check">
        <label>
          <input type="checkbox" /> Enable GitHub PR auto-create
        </label>
      </div>
      <div className="form-check">
        <label>
          <input type="checkbox" /> Dry-run (preview only)
        </label>
      </div>

      <div className="form-actions">
        <button
          className="btn"
          onClick={() => {
            setGithubToken("");
            setJiraToken("");
            setPrompt("");
            localStorage.removeItem("github_token");
            localStorage.removeItem("jira_token");
            localStorage.removeItem("prompt");
          }}
        >
          Reset
        </button>
        <button
          className="btn primary"
          onClick={() =>
            saveSettings({
              prompt,
              github_token: githubToken,
              jira_token: jiraToken,
            })
          }
        >
          Save Settings
        </button>
      </div>

      {loading && <div className="center">Saving...</div>}
    </div>
  );
}
