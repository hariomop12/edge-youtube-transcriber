export default {
  async fetch(request, env, ctx) {
    const url = new URL(request.url);
    const corsHeaders = {
      'Access-Control-Allow-Origin': '*',
      'Access-Control-Allow-Methods': 'GET, POST, DELETE, OPTIONS',
      'Access-Control-Allow-Headers': 'Content-Type, Authorization',
    };

    if (request.method === 'OPTIONS') {
      return new Response(null, { headers: corsHeaders });
    }

    try {
      if (url.pathname === '/api/jobs' && request.method === 'POST') {
        return handleCreateJob(request, env, ctx);
      }
      if (url.pathname.startsWith('/api/jobs/') && request.method === 'GET') {
        const id = url.pathname.split('/')[3];
        if (url.pathname.endsWith('/transcript')) {
          return handleGetTranscript(id, env);
        }
        return handleGetJob(id, env);
      }
      if (url.pathname.startsWith('/api/jobs/') && request.method === 'DELETE') {
        const id = url.pathname.split('/')[3];
        return handleDeleteJob(id, env);
      }
      if (url.pathname === '/api/search' && request.method === 'GET') {
        return handleSearch(url, env);
      }

      return new Response('Not Found', { status: 404, headers: corsHeaders });
    } catch (err) {
      return new Response(JSON.stringify({ error: err.message }), {
        status: 500,
        headers: { ...corsHeaders, 'Content-Type': 'application/json' },
      });
    }
  },
};

async function handleCreateJob(request, env, ctx) {
  const { youtube_url } = await request.json();
  if (!youtube_url) {
    return new Response(JSON.stringify({ error: 'youtube_url required' }), {
      status: 400,
      headers: { 'Content-Type': 'application/json' },
    });
  }

  const id = crypto.randomUUID();
  const job = {
    id,
    youtube_url,
    status: 'pending',
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  };

  // Insert into D1
  await env.DB.prepare(
    `INSERT INTO jobs (id, youtube_url, status, created_at, updated_at)
     VALUES (?, ?, ?, ?, ?)`
  ).bind(job.id, job.youtube_url, job.status, job.created_at, job.updated_at).run();

  // Kick off async transcription via Workers AI
  ctx.waitUntil(processTranscription(id, youtube_url, env));

  return new Response(JSON.stringify(job), {
    status: 202,
    headers: { 'Content-Type': 'application/json' },
  });
}

async function processTranscription(jobId, youtubeUrl, env) {
  try {
    // Update status
    await env.DB.prepare(
      `UPDATE jobs SET status = 'processing', updated_at = ? WHERE id = ?`
    ).bind(new Date().toISOString(), jobId).run();

    // 1. Download audio from YouTube via yt-dlp or similar
    // In production, use a sidecar or a WASM-based solution
    // For now, we simulate with Workers AI Audio API

    // 2. Transcribe with Whisper via Workers AI
    // const audio = await fetchAudioFromYouTube(youtubeUrl);
    // const result = await env.AI.run('@cf/openai/whisper', { audio });

    // 3. Store transcript in R2
    // await env.TRANSCRIPTS.put(`${jobId}.json`, JSON.stringify(result));

    // 4. Update D1 with completion
    // await env.DB.prepare(`
    //   UPDATE jobs SET status = 'done', transcript_key = ?, updated_at = ? WHERE id = ?
    // `).bind(`${jobId}.json`, new Date().toISOString(), jobId).run();
  } catch (err) {
    await env.DB.prepare(
      `UPDATE jobs SET status = 'failed', error = ?, updated_at = ? WHERE id = ?`
    ).bind(err.message, new Date().toISOString(), jobId).run();
  }
}

async function handleGetJob(id, env) {
  const row = await env.DB.prepare(
    'SELECT * FROM jobs WHERE id = ?'
  ).bind(id).first();
  if (!row) {
    return new Response(JSON.stringify({ error: 'not found' }), { status: 404 });
  }
  return new Response(JSON.stringify(row));
}

async function handleGetTranscript(id, env) {
  const transcript = await env.TRANSCRIPTS.get(`${id}.json`);
  if (!transcript) {
    return new Response(JSON.stringify({ error: 'transcript not found' }), { status: 404 });
  }
  return new Response(transcript, {
    headers: { 'Content-Type': 'application/json' },
  });
}

async function handleDeleteJob(id, env) {
  await env.DB.prepare('DELETE FROM jobs WHERE id = ?').bind(id).run();
  await env.TRANSCRIPTS.delete(`${id}.json`);
  return new Response(null, { status: 204 });
}

async function handleSearch(url, env) {
  const q = url.searchParams.get('q');
  if (!q) {
    return new Response(JSON.stringify({ error: 'q parameter required' }), { status: 400 });
  }
  // Simple LIKE search via D1
  const rows = await env.DB.prepare(
    `SELECT id, youtube_url, status, language, created_at
     FROM jobs WHERE status = 'done' AND id IN (
       SELECT job_id FROM transcripts WHERE content LIKE ?
     ) ORDER BY created_at DESC LIMIT 20`
  ).bind(`%${q}%`).all();
  return new Response(JSON.stringify(rows.results || []));
}
