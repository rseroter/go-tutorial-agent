# ✍️ Go Tutorial Agent

A powerful, Go-based technical writing agent built using the **Google Agent Development Kit (ADK)**. This agent specializes in drafting high-quality Google Cloud tutorials, leveraging real-time search and developer documentation to ensure accuracy.

## 🏗️ Architecture

![Solution Architecture](solution_architecture_v2_1778035389025.png)

The system consists of a central **Tutorial Agent** (orchestrated by Gemini 2.5 Flash) that coordinates with specialized tools and sub-agents to research, draft, and publish content.

---

## 🌟 Key Features

-   **Intelligent Drafting**: Acts as a technical writer to create structured markdown tutorials.
-   **Multi-Agent Architecture**: Uses a dedicated Search Agent for web research.
-   **Developer Knowledge Integration**: Connects to the Google Developer Knowledge corpus via **Model Context Protocol (MCP)**.
-   **Dual Confirmation Flows**:
    -   **Standard**: Simple "Yes/No" tool confirmation for publishing.
    -   **Advanced**: A multi-stage review process allowing for "Approved", "Rejected", or "Update" status with reviewer notes.
-   **Local Publishing**: Automatically saves approved tutorials to the `tutorials/` directory.

---

## 🏗️ Technology Stack

-   **Language**: [Go](https://go.dev/) (1.26+)
-   **Framework**: [Agent Development Kit (ADK)](https://github.com/google/adk)
-   **Model**: [Gemini 2.5 Flash](https://ai.google.dev/)
-   **Data Sources**: Google Search & Google Developer Knowledge MCP.

---

## 🚀 Getting Started

### Prerequisites

1.  **Google Cloud Project**: An active GCP project with the Gemini API enabled.
2.  **Authentication**: Ensure you have [Application Default Credentials (ADC)](https://cloud.google.com/docs/authentication/provide-credentials-adc) configured:
    ```bash
    gcloud auth application-default login
    ```
3.  **Go Installed**: Version 1.26 or higher.

### Environment Setup

Set the following environment variables:

```bash
export GOOGLE_CLOUD_PROJECT="your-project-id"
export ADK_AGENT="tutorial" # Options: 'tutorial' or 'advanced'
```

### Installation

Clone the repository and install dependencies:

```bash
go mod download
```

### Running the Agent

You can run the agent in different modes using the environment variable `ADK_AGENT` and the ADK launcher subcommands.

#### CLI Mode (Terminal)
To interact with the agent directly in your terminal:
```bash
ADK_AGENT=tutorial go run .
```

#### Web API Mode
To start the agent as a local web service (API only):
```bash
ADK_AGENT=tutorial go run . web api
```

#### Web UI Mode
To start the agent with the **Web UI** and API:
```bash
ADK_AGENT=tutorial go run . web api webui
```

> [!TIP]
> Change `ADK_AGENT=tutorial` to `ADK_AGENT=advanced` to test the multi-stage review and approval flow.

---

## 🔄 Tutorial Workflow

1.  **Drafting**: Provide a prompt to the agent (e.g., "Write a tutorial on Cloud Run").
2.  **Research**: The agent uses search and MCP to gather technical details.
3.  **Review**: The agent presents the draft to the user.
4.  **Publishing**:
    -   In **Standard Mode**, you simply confirm the `publish_tutorial` action.
    -   In **Advanced Mode**, you provide a status and notes via the `publish_tutorial_advanced` tool.
5.  **Output**: Once published, find your tutorial in the `./tutorials` folder.

---

## 📁 Project Structure

-   `main.go`: Application entry point and agent factory.
-   `tutorial_agent.go`: Implementation of the standard tutorial agent.
-   `advanced_agent.go`: Implementation of the agent with advanced confirmation logic.
-   `tutorials/`: Default output directory for generated markdown files.
