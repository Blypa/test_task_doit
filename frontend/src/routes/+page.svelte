<script lang="ts">
	import { tick } from 'svelte';
	import { marked } from 'marked';

	interface Message {
		role: 'user' | 'assistant';
		content: string;
	}

	const initialMessage: Message = {
		role: 'assistant',
		content:
			"Hi! I'm your travel advisor. Tell me what kind of holiday you're dreaming of — include your preferences like destination region, travel month, budget, and who you're travelling with.\n\n*Example: \"Warm beach holiday in Europe, September, under €2000, travelling with kids\"*"
	};

	let messages: Message[] = [initialMessage];
	let input = '';
	let loading = false;
	let sent = false;
	let messagesEl: HTMLElement;

	function restart() {
		messages = [initialMessage];
		input = '';
		sent = false;
		loading = false;
	}

	async function scrollToBottom() {
		await tick();
		messagesEl?.scrollTo({ top: messagesEl.scrollHeight, behavior: 'smooth' });
	}

	async function send() {
		const text = input.trim();
		if (!text || loading) return;

		input = '';
		sent = true;
		messages = [...messages, { role: 'user', content: text }];
		loading = true;
		await scrollToBottom();

		try {
			const res = await fetch('/api/v1/chat', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ message: text })
			});

			if (!res.ok) {
				const err = await res.json().catch(() => ({ error: 'Unknown error' }));
				throw new Error(err.error ?? 'Request failed');
			}

			const data = await res.json();
			messages = [...messages, { role: 'assistant', content: data.reply }];
		} catch (e: any) {
			messages = [
				...messages,
				{ role: 'assistant', content: `Sorry, something went wrong: ${e.message}` }
			];
		} finally {
			loading = false;
			await scrollToBottom();
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			send();
		}
	}

	function renderMarkdown(text: string): string {
		return marked.parse(text) as string;
	}

	const examples = [
		'Warm beach holiday in Europe, September, under €2000, with kids',
		'City break in Eastern Europe, weekend in November, budget €500, couple',
		'Adventure hiking trip in Scandinavia, July, under €3000, solo'
	];
</script>

<svelte:head>
	<title>Travel Advisor</title>
</svelte:head>

<div class="app">
	<header>
		<div class="header-inner">
			<span class="logo">✈ Travel Advisor</span>
			<span class="subtitle">Powered by OpenAI + OpenTripMap</span>
			{#if sent}
				<button class="restart-btn" on:click={restart}>↺ New search</button>
			{/if}
		</div>
	</header>

	<main>
		<div class="messages" bind:this={messagesEl}>
			{#each messages as msg}
				<div class="message {msg.role}">
					<div class="bubble">
						{#if msg.role === 'assistant'}
							<!-- eslint-disable-next-line svelte/no-at-html-tags -->
							{@html renderMarkdown(msg.content)}
						{:else}
							{msg.content}
						{/if}
					</div>
				</div>
			{/each}

			{#if loading}
				<div class="message assistant">
					<div class="bubble typing">
						<span></span><span></span><span></span>
					</div>
				</div>
			{/if}
		</div>

		{#if messages.length === 1}
			<div class="examples">
				<p class="examples-label">Try an example:</p>
				<div class="examples-list">
					{#each examples as ex}
						<button
							class="example-chip"
							on:click={() => {
								input = ex;
								send();
							}}
						>
							{ex}
						</button>
					{/each}
				</div>
			</div>
		{/if}

		<div class="input-area" class:locked={sent}>
			<textarea
				bind:value={input}
				on:keydown={handleKeydown}
				placeholder="Describe your ideal holiday… (Enter to send, Shift+Enter for new line)"
				rows="2"
				disabled={loading || sent}
			></textarea>
			<button class="send-btn" on:click={send} disabled={loading || sent || !input.trim()}>
				{#if loading}
					<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<circle cx="12" cy="12" r="10" stroke-dasharray="31.4" stroke-dashoffset="10">
							<animateTransform attributeName="transform" type="rotate" from="0 12 12" to="360 12 12" dur="1s" repeatCount="indefinite"/>
						</circle>
					</svg>
				{:else}
					<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
						<line x1="22" y1="2" x2="11" y2="13"></line>
						<polygon points="22 2 15 22 11 13 2 9 22 2"></polygon>
					</svg>
				{/if}
			</button>
		</div>
	</main>
</div>

<style>
	:global(*) {
		box-sizing: border-box;
		margin: 0;
		padding: 0;
	}

	:global(body) {
		font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
		background: #f0f4f8;
		height: 100dvh;
	}

	.app {
		display: flex;
		flex-direction: column;
		height: 100dvh;
		max-width: 860px;
		margin: 0 auto;
	}

	header {
		background: #1a56db;
		color: white;
		padding: 14px 20px;
		flex-shrink: 0;
		box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
	}

	.header-inner {
		display: flex;
		align-items: baseline;
		gap: 12px;
	}

	.logo {
		font-size: 1.2rem;
		font-weight: 700;
		letter-spacing: -0.3px;
	}

	.subtitle {
		font-size: 0.8rem;
		opacity: 0.75;
	}

	.restart-btn {
		margin-left: auto;
		background: rgba(255, 255, 255, 0.15);
		border: 1px solid rgba(255, 255, 255, 0.4);
		color: white;
		border-radius: 8px;
		padding: 5px 12px;
		font-size: 0.82rem;
		cursor: pointer;
		transition: background 0.15s;
	}

	.restart-btn:hover {
		background: rgba(255, 255, 255, 0.25);
	}

	main {
		display: flex;
		flex-direction: column;
		flex: 1;
		overflow: hidden;
		padding: 0 12px 12px;
	}

	.messages {
		flex: 1;
		overflow-y: auto;
		padding: 16px 0;
		display: flex;
		flex-direction: column;
		gap: 12px;
		scroll-behavior: smooth;
	}

	.message {
		display: flex;
	}

	.message.user {
		justify-content: flex-end;
	}

	.message.assistant {
		justify-content: flex-start;
	}

	.bubble {
		max-width: 78%;
		padding: 12px 16px;
		border-radius: 18px;
		line-height: 1.55;
		font-size: 0.95rem;
	}

	.message.user .bubble {
		background: #1a56db;
		color: white;
		border-bottom-right-radius: 4px;
	}

	.message.assistant .bubble {
		background: white;
		color: #1a202c;
		border-bottom-left-radius: 4px;
		box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
	}

	/* Markdown styles inside assistant bubbles */
	.message.assistant .bubble :global(h1),
	.message.assistant .bubble :global(h2),
	.message.assistant .bubble :global(h3) {
		margin: 14px 0 6px;
		font-weight: 700;
		color: #1a56db;
	}

	.message.assistant .bubble :global(h1) { font-size: 1.15rem; }
	.message.assistant .bubble :global(h2) { font-size: 1.05rem; }
	.message.assistant .bubble :global(h3) { font-size: 0.97rem; }

	.message.assistant .bubble :global(p) {
		margin-bottom: 8px;
	}

	.message.assistant .bubble :global(ul),
	.message.assistant .bubble :global(ol) {
		padding-left: 20px;
		margin-bottom: 8px;
	}

	.message.assistant .bubble :global(li) {
		margin-bottom: 4px;
	}

	.message.assistant .bubble :global(strong) {
		font-weight: 600;
	}

	.message.assistant .bubble :global(em) {
		color: #4a5568;
	}

	.message.assistant .bubble :global(code) {
		background: #edf2f7;
		padding: 1px 5px;
		border-radius: 4px;
		font-size: 0.88em;
	}

	/* Typing indicator */
	.bubble.typing {
		display: flex;
		align-items: center;
		gap: 5px;
		padding: 14px 18px;
	}

	.bubble.typing span {
		display: block;
		width: 8px;
		height: 8px;
		background: #a0aec0;
		border-radius: 50%;
		animation: bounce 1.2s infinite;
	}

	.bubble.typing span:nth-child(2) { animation-delay: 0.2s; }
	.bubble.typing span:nth-child(3) { animation-delay: 0.4s; }

	@keyframes bounce {
		0%, 60%, 100% { transform: translateY(0); }
		30% { transform: translateY(-6px); }
	}

	/* Example chips */
	.examples {
		padding: 0 0 12px;
	}

	.examples-label {
		font-size: 0.8rem;
		color: #718096;
		margin-bottom: 8px;
	}

	.examples-list {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}

	.example-chip {
		background: white;
		border: 1px solid #cbd5e0;
		border-radius: 20px;
		padding: 6px 14px;
		font-size: 0.82rem;
		color: #2d3748;
		cursor: pointer;
		transition: background 0.15s, border-color 0.15s;
	}

	.example-chip:hover {
		background: #ebf4ff;
		border-color: #1a56db;
		color: #1a56db;
	}

	/* Input area */
	.input-area {
		display: flex;
		gap: 8px;
		align-items: flex-end;
		background: white;
		border: 1.5px solid #cbd5e0;
		border-radius: 16px;
		padding: 8px 8px 8px 14px;
		transition: border-color 0.15s;
		box-shadow: 0 1px 4px rgba(0, 0, 0, 0.06);
	}

	.input-area:focus-within {
		border-color: #1a56db;
	}

	textarea {
		flex: 1;
		border: none;
		outline: none;
		resize: none;
		font-size: 0.95rem;
		font-family: inherit;
		line-height: 1.5;
		background: transparent;
		color: #1a202c;
	}

	textarea::placeholder {
		color: #a0aec0;
	}

	textarea:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	.input-area.locked {
		background: #f7fafc;
		border-color: #e2e8f0;
	}

	.send-btn {
		flex-shrink: 0;
		width: 38px;
		height: 38px;
		border: none;
		border-radius: 10px;
		background: #1a56db;
		color: white;
		cursor: pointer;
		display: flex;
		align-items: center;
		justify-content: center;
		transition: background 0.15s, opacity 0.15s;
	}

	.send-btn:disabled {
		background: #a0aec0;
		cursor: not-allowed;
	}

	.send-btn:not(:disabled):hover {
		background: #1648c0;
	}
</style>
