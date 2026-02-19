The "Distributed Health Checker" (Networking & Timeouts)
Instead of processing local files, build a tool that monitors the uptime of a list of 1,000+ URLs.

The Goal: Write a program that takes a text file of URLs and checks their status code (e.g., 200 OK).

The Twist: You must use http.Client with a custom context.Timeout. If a website doesn't respond in 2 seconds, the worker must abandon the task and report a "Timeout" error.

Key Concept: Learning how to prevent one slow external dependency from hanging your entire application.