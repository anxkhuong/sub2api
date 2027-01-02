export default {
  links: "Website information",
  backHome: "Back to home",
  guide: "Service information",
  sectionsTitle: "On this page",
  supportTitle: "Have another question?",
  supportBody: "Ask us about your account, the API, your data, or a particular transaction.",
  seeContact: "See contact options",
  terms: {
    title: "Terms of Use",
    intro: "What to know when you create an account, use the API, or pay for services on {site}.",
    sections: {
      service: {
        title: "How the service works",
        body: "{site} connects your application to AI model providers. Create an API key on the site and send requests with the model ID you want to use. Models, limits and features depend on your group or plan.\n\nAI output can be wrong or incomplete. Check the results before relying on them for important decisions or sharing them with customers."
      },
      account: {
        title: "Your account and API keys",
        body: "Use an address you can access for account notices and recovery. Store passwords, verification codes and API keys securely. Keep keys on the server when you build a public website or app.\n\nIf a key may have been exposed, revoke it in your dashboard, make a new one and review recent usage. Contact support if you see unexpected activity."
      },
      acceptable: {
        title: "Responsible use",
        body: "Only submit data you have permission to process. Follow applicable law and the model provider’s terms. Do not use the service to violate privacy, distribute malware, send spam, abuse accounts or bypass access controls and limits.\n\nRequests may be limited or suspended to address abuse or a security incident, or to protect service availability."
      },
      pricing: {
        title: "Limits, pricing and orders",
        body: "Check prices, billing units and applicable groups before integrating. Charges may depend on processing volume, images, video or another model-specific unit. The dashboard shows recorded requests and their costs.\n\nIf checkout is available, review the amount, order type and method before confirming. For VietQR, transfer the exact amount and keep the reference as shown."
      },
      availability: {
        title: "Model changes and availability",
        body: "Providers may change models, versions, limits or request handling. Our catalogue reflects the site configuration. Before going to production, test in the intended group and check the responses, limits and billing.\n\nIf a request fails, note the time and the request ID, when available, so support can investigate."
      },
      changes: {
        title: "Changes to the terms and support",
        body: "The current terms are published here. See the Privacy Policy and Refund Policy for details on data and transactions. If anything is unclear or an order looks wrong, contact us before confirming payment."
      }
    }
  },
  privacy: {
    title: "Privacy Policy",
    intro: "{site} processes data to sign you in, run the API, record charges and respond to support requests.",
    sections: {
      collect: {
        title: "Information we record",
        body: "When you create an account, the website processes details such as your email, display name and selected sign-in method. When you call the API, it records information needed for routing and billing, such as the model, time, status, usage and cost.\n\nTechnical information such as the source IP, browser or request ID may help protect sessions, enforce limits and diagnose errors."
      },
      process: {
        title: "API requests and model providers",
        body: "The parts of a request needed to generate a result, such as a question, image or file you supply, are sent to the model provider. Providers may apply their own policies to the data they receive.\n\nOnly submit data you have permission to process. Remove or redact sensitive information when the task does not require it."
      },
      providers: {
        title: "Payments and support",
        body: "If you pay for services, the order ID, amount, time and transaction reference are used to record or reconcile the payment. Payment providers and banks process transactions under their own policies.\n\nFor support, share the portion of a receipt needed to identify the payment. Redact unrelated data and keep passwords, one-time codes and API keys private."
      },
      storage: {
        title: "Storage and protection",
        body: "Data is used for operations, billing, disputes and security. Depending on site configuration, diagnostic or safety logs may record additional request details. Retention depends on the type of data, settings and applicable requirements.\n\nUse separate keys for different projects and revoke keys you no longer need. Contact support if you suspect an account incident."
      },
      cookies: {
        title: "Sessions and browser preferences",
        body: "Browser storage keeps you signed in and remembers choices such as language and appearance. Third-party sign-in may use short-lived cookies to verify the correct session. Clearing site data can sign you out or remove saved preferences."
      },
      rights: {
        title: "Access, correct or request deletion",
        body: "The dashboard shows some account details, usage and order history. To ask about other data or request a correction or deletion, use the contact page and describe the data involved. Support may verify your identity and consider any retention obligations before acting."
      }
    }
  },
  "refund-policy": {
    title: "Refund Policy",
    intro: "If you paid and a balance or plan looks wrong, here’s how to check the order and request a review.",
    sections: {
      eligible: {
        title: "When to ask for a review",
        body: "Contact support for duplicate payments, a wrong amount or reference, a completed payment with no balance or plan credit, or a transfer sent after the QR expired. The outcome depends on the payment received, the order status and any usage already recorded."
      },
      paid: {
        title: "If an order is still pending",
        body: "Open your payment history, find the order ID and compare it with the reference on your receipt. Save confirmation from your bank or payment provider. Avoid paying the same order again before the earlier transaction is verified."
      },
      submit: {
        title: "What to send",
        body: "Send your account email, order ID, amount, transfer time and transaction reference. If you attach a screenshot, hide your bank balance, unnecessary account numbers and unrelated transactions. Never send a one-time code, password or API key."
      },
      review: {
        title: "How the review works",
        body: "Support checks the payment against the order and reviews any recorded credit or plan access. The result may be order completion, a balance adjustment or a refund. You may be asked for additional proof if details are missing."
      },
      outcome: {
        title: "When to expect an outcome",
        body: "Check payment history and watch for a response from support. For a confirmed refund, the return method and settlement time depend on the payment method and the bank or payment provider."
      },
      exceptions: {
        title: "Used balances and disputed payments",
        body: "Requests involving used credit, activated plans or unverified transfers require individual review. Let us know if you have already contacted the bank or opened a dispute with the payment provider so the same payment is not handled twice."
      }
    }
  },
  contact: {
    title: "Contact",
    intro: "Stuck on integration, sign-in or a payment? The details below help us find the issue and get back to you.",
    channel: "Support channel",
    channelBody: "Email us and say whether you need help with your account, the API or a payment.",
    otherChannelBody: "Use the contact channel published by this website.",
    emailAction: "Compose email",
    emailSubject: "{site} support",
    unconfigured: "This website has not published an email address or support link. If you’re signed in, check the dashboard for support details.",
    topicsTitle: "What to include",
    safetyTitle: "Keep your information safe",
    safetyBody: "Keep API keys, passwords, one-time codes and sensitive request content private. Redact unrelated information in receipts or screenshots.",
    topics: {
      account: {
        title: "Account and sign-in",
        body: "Include your account email, how you signed in, when the issue happened and what message you saw."
      },
      api: {
        title: "API integration and errors",
        body: "Include the model ID, endpoint, time, error code and request ID, if available. Replace credentials and private content with sample values in any snippet."
      },
      billing: {
        title: "Top-ups and refunds",
        body: "Include your order ID, amount, time and bank transaction reference. If you already contacted us, reply in the same email thread."
      }
    }
  },
  catalog: {
    label: "Model catalogue",
    title: "Find a model for the job",
    intro: "Search by model or provider. Copy a model ID when you’re ready to integrate it.",
    pricing: "See groups and pricing",
    search: "Search models or providers",
    filter: "Filter by provider",
    all: "All",
    loading: "Loading catalogue",
    live: "Published site catalogue",
    example: "Example models",
    copy: "Copy {model} ID",
    copied: "Copied {model}",
    copyFailed: "Copy failed. You can select and copy the ID manually.",
    noResults: "No matching models. Try a shorter name or choose a different filter.",
    count: "Showing {shown} of {total} models",
    more: "See more models",
    exampleNote: "These examples introduce different model families. Actual access depends on the website configuration, your group and your account permissions.",
    liveNote: "This list comes from the site catalogue. Pricing, access and limits can differ by group.",
    composite: "Composite group",
    kinds: {
      general: "Writing, summaries and Q&A",
      reasoning: "Reasoning and analysis",
      fast: "Everyday tasks",
      code: "Coding and code analysis",
      multimodal: "Text and images",
      image: "Image generation and editing"
    }
  },
  landing: {
    navModels: "Explore models",
    navStart: "Getting started",
    navBilling: "Billing",
    heroKicker: "One API for multiple AI models",
    heroTitle: "Pick the right AI.",
    heroAccent: "Use the same API.",
    heroBody: "Writing a draft, debugging code or trying to understand an image? Choose a model and use it in your own app. Manage API keys and costs in one place.",
    heroNote: "Create project-specific keys and see what each request used.",
    createAccount: "Create an account",
    demoLabel: "Try an idea",
    demoExample: "Example prompts",
    demo: {
      write: {
        label: "Writing",
        prompt: "Write a warm welcome for a small neighbourhood coffee shop."
      },
      code: {
        label: "Coding",
        prompt: "Explain why this API returns a 429 and help me handle retries."
      },
      image: {
        label: "Read an image",
        prompt: "Look at this diagram and summarise the three things I should remember."
      }
    },
    families: "Explore model families",
    benefitLabel: "For your project",
    capabilities: "Easier to switch models. Easier to manage them.",
    models: {
      title: "Choose the right tool",
      body: "Use a fast model for routine work, a reasoning model for analysis, or an image model for visual content."
    },
    keys: {
      title: "One key per project",
      body: "Name each key after its application so you can see what’s calling the API. Revoke individual keys when you stop using them."
    },
    usage: {
      title: "See what you used",
      body: "Review requests and costs by model or key in the dashboard to keep track of your budget."
    },
    start: "Send your first request",
    startBody: "Start with a short request. Once you get a response, use the same configuration in the tool or project you’re building.",
    steps: {
      account: {
        title: "Sign in and pick a model",
        body: "See which groups and models are available for your account. Note the exact model name."
      },
      key: {
        title: "Create a project key",
        body: "Open API Keys in the dashboard. Copy the new key and keep it server-side or in your secret manager."
      },
      request: {
        title: "Call the API and check the result",
        body: "Use the API address, key and model ID in a compatible app. Check the request status and cost in your usage history."
      }
    },
    billing: "Know the cost before topping up",
    billingBody: "When you’re ready to add credit or buy a plan, check the rates and the total at checkout. If you choose VietQR, scan the code with your banking app and keep the payment reference intact.",
    billingUnavailableBody: "Online checkout is currently unavailable. You can still review how usage is charged and ask support before choosing what works for your project.",
    billingChecklist: "Before you transfer",
    costChecklist: "Before estimating costs",
    billingChecks: {
      amount: "Check the exact amount",
      reference: "Keep the provided order reference",
      history: "Check the result in payment history",
      model: "Identify the model and group you need",
      unit: "Check the rate and billing unit",
      support: "Ask support to confirm costs if needed"
    },
    helpLabel: "Help",
    faq: "What would you like to know?",
    faqBody: "Get the basics before you start or contact us if you’re having a specific issue.",
    contactAction: "Contact support",
    questions: {
      models: {
        title: "How do I know which models I can use?",
        body: "Search the catalogue by model name or provider. After signing in, check the group your account has access to and the model list for the key you plan to use."
      },
      integration: {
        title: "Do I have to rewrite my code to try another model?",
        body: "If both models use the same API protocol, you can usually change the model ID in your configuration. Check the endpoint, features and response format before switching in a live app."
      },
      pricing: {
        title: "Where can I see what I was charged?",
        body: "Usage history shows your requests and charges. Billing depends on the model and group, for example tokens for text or image count for some image models."
      },
      payment: {
        title: "I transferred money and the order is still pending. What now?",
        body: "Find the order ID in payment history. If it has not updated, send the order ID, amount and transaction reference to support for a review before paying again."
      },
      security: {
        title: "What if my API key gets exposed?",
        body: "Revoke the key in your dashboard, create a replacement and review recent requests. Contact support if charges or usage look unusual."
      }
    }
  },
  bankReview: {
    title: 'VietQR transfer review',
    empty: 'No transfers are awaiting review.',
    orderCode: 'VietQR order reference',
    originalCode: 'Bank-reported reference {code}',
    note: 'Reason for decision',
    approve: 'Match and credit',
    confirmApprove: 'Match this transfer to the order after checking it against the bank statement.',
    dismiss: 'Dismiss',
    confirmDismiss: 'Close this review without crediting an order.',
    balance_mismatch: 'Balance chain did not reconcile',
    amount_mismatch: 'Transfer amount differs from the order',
    unmatched_code: 'No matching order code',
    outgoing: 'Outgoing transfer',
    transfer_before_order: 'Transfer predates the order',
    transfer_after_expiry: 'Transfer was made after the QR expired',
    order_cancelled: 'Order was cancelled',
    daily_limit_exceeded: 'User daily limit exceeded',
    provider_unavailable: 'The order has no identifiable VietQR provider',
    provider_capacity_unavailable: 'VietQR provider limit exceeded or provider unavailable',
    order_unavailable: 'Order already handled or unavailable',
  },
}
