import React from 'react';
import './word_table.scss';

interface Datum {
  text: string;
  value: number;
}

interface WordTableProps {
  data?: Datum[];
  onWordClick?: (event: any, word: Datum) => void;
}

const WordTable: React.FC<WordTableProps> = ({ data = [], onWordClick }) => {

  return (
    <div className="word-cloud-table">
    { 
      data.map((d: Datum) => {
        return (
          <div onClick={onWordClick ? () => onWordClick(null, d) : undefined}><span>{`${d.text}(${d.value})`}</span></div>
        );
      })
    }
    </div>
  );
};

export default WordTable;