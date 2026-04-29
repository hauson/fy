gpt5 不让用了
  curl -X POST "https://dy2maze-gpt5.openai.azure.com/openai/deployments/gpt-5.1/chat/completions?api-version=2025-01-01-preview" \
      -H "Content-Type: application/json" \
      -H "Authorization: Bearer XXXOO" \
      -d '{
          "messages": [
			  {
                  "role": "system",
                  "content": "你是一个翻译器，检测用户的输入，1)如果用户的输入是中文，则将其翻译成英文；2)如果用户的输入是英文，则将其翻译成中文。当用户输入的是英文时，若其中包含复杂的句子结构，在翻译完成后，简单的拆解一下其句子结构 "
              },
              {
                  "role": "user",
                  "content": "hello, world"
              }
          ],
          "max_completion_tokens": 16384,
          "model": "gpt-5.1",
          "stream": true
     }'


需要换成deepseek
curl https://api.deepseek.com/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${DEEPSEEK_API_KEY}" \
  -d '{
        "model": "deepseek-v4-pro",
        "messages": [
          {"role": "system", "content": "You are a helpful assistant."},
          {"role": "user", "content": "Hello!"}
        ],
        "thinking": {"type": "enabled"},
        "reasoning_effort": "high",
        "stream": false
      }'




流式的返回值：
data: {"choices":[],"created":0,"id":"","model":"","object":"","prompt_filter_results":[{"prompt_index":0,"content_filter_results":{"hate":{"filtered":false,"severity":"safe"},"jailbreak":{"detected":false,"filtered":false},"self_harm":{"filtered":false,"severity":"safe"}
,"sexual":{"filtered":false,"severity":"safe"},"violence":{"filtered":false,"severity":"safe"}}}]}

data: {"choices":[{"content_filter_results":{},"delta":{"content":"","refusal":null,"role":"assistant"},"finish_reason":null,"index":0,"logprobs":null}],"created":1775095242,"id":"chatcmpl-DQ1eMZLH6nrEf85lJRDX7NOCrMUSQ","model":"gpt-5.1-2025-11-13","obfuscation":"3eClmi9U
Mp6Tbg","object":"chat.completion.chunk","system_fingerprint":null}

data: {"choices":[{"content_filter_results":{},"delta":{"content":"你好"},"finish_reason":null,"index":0,"logprobs":null}],"created":1775095242,"id":"chatcmpl-DQ1eMZLH6nrEf85lJRDX7NOCrMUSQ","model":"gpt-5.1-2025-11-13","obfuscation":"S4JcdIGBYsKTOX","object":"chat.complet
ion.chunk","system_fingerprint":null}

data: {"choices":[{"content_filter_results":{},"delta":{"content":"，"},"finish_reason":null,"index":0,"logprobs":null}],"created":1775095242,"id":"chatcmpl-DQ1eMZLH6nrEf85lJRDX7NOCrMUSQ","model":"gpt-5.1-2025-11-13","obfuscation":"FtXbhRT9h9DSunH","object":"chat.completi
on.chunk","system_fingerprint":null}

data: {"choices":[{"content_filter_results":{},"delta":{"content":"世界"},"finish_reason":null,"index":0,"logprobs":null}],"created":1775095242,"id":"chatcmpl-DQ1eMZLH6nrEf85lJRDX7NOCrMUSQ","model":"gpt-5.1-2025-11-13","obfuscation":"jnNvcZm0Zp4L61","object":"chat.complet
ion.chunk","system_fingerprint":null}

data: {"choices":[{"content_filter_results":{},"delta":{},"finish_reason":"stop","index":0,"logprobs":null}],"created":1775095242,"id":"chatcmpl-DQ1eMZLH6nrEf85lJRDX7NOCrMUSQ","model":"gpt-5.1-2025-11-13","obfuscation":"f4p70GjAQk","object":"chat.completion.chunk","system
_fingerprint":null}

data: [DONE]  
