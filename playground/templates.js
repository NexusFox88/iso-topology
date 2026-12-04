function scene(parts,edges){return `# Architecture only. The engine supplies presentation and layout.\nnodes:\n  scene:\n    shape: composite\n    parts:\n${parts.map(([id,label,shape='rectangle'])=>`      - {id: ${id}, shape: ${shape}, label: "${label}"}`).join('\n')}\n    connectors:\n${edges.map(([from,to])=>`      - {from: ${from}, to: ${to}, routing: orthogonal}`).join('\n')}\n`;}
export const templates={
 service:{name:'Go service',source:scene([['user','Client','rectangle'],['api','API'],['db','Database','cylinder']],[['user','api'],['api','db']])},
 cache:{name:'Service with cache',source:scene([['user','Client','rectangle'],['api','API'],['db','Database','cylinder'],['cache','Cache','cylinder']],[['user','api'],['api','db'],['api','cache']])},
rag:{name:'RAG pipeline',source:scene([['docs','Docs'],['etl','ETL'],['embedder','Embedder'],['vector','Vector DB','cylinder'],['app','App'],['retriever','Retriever'],['llm','LLM']],[['docs','etl'],['etl','embedder'],['embedder','vector'],['app','retriever'],['retriever','vector'],['retriever','llm']])},
 mcp:{name:'MCP tools',source:scene([['client','MCP client'],['transport','stdio'],['server','MCP server'],['tool','Tool handler']],[['client','transport'],['transport','server'],['server','tool']])}
};
