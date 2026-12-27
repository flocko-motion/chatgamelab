import { Anchor } from '@mantine/core';
import { Fragment, useMemo } from 'react';
import { ItemText, type SizedTextProps } from '@components/typography';

interface TextWithLinksProps extends Omit<SizedTextProps, 'children' | 'style'> {
  children: string;
}

/**
 * Text component that automatically converts URLs to clickable links.
 * URLs are opened in a new tab with security attributes. A long URL or word
 * breaks rather than running past the edge.
 */
export function TextWithLinks({ children, ...textProps }: TextWithLinksProps) {
  const parts = useMemo(() => {
    // Match URLs starting with http:// or https://
    const urlRegex = /(https?:\/\/[^\s]+)/g;
    const segments: Array<{ type: 'text' | 'link'; content: string }> = [];
    let lastIndex = 0;
    let match;

    while ((match = urlRegex.exec(children)) !== null) {
      // Add text before the URL
      if (match.index > lastIndex) {
        segments.push({ type: 'text', content: children.slice(lastIndex, match.index) });
      }
      // Add the URL
      segments.push({ type: 'link', content: match[0] });
      lastIndex = match.index + match[0].length;
    }

    // Add remaining text after last URL
    if (lastIndex < children.length) {
      segments.push({ type: 'text', content: children.slice(lastIndex) });
    }

    return segments;
  }, [children]);

  return (
    <ItemText {...textProps} style={{ overflowWrap: 'anywhere' }}>
      {parts.map((part, index) => (
        <Fragment key={index}>
          {part.type === 'link' ? (
            <Anchor href={part.content} target="_blank" rel="noopener noreferrer">
              {part.content}
            </Anchor>
          ) : (
            part.content
          )}
        </Fragment>
      ))}
    </ItemText>
  );
}
