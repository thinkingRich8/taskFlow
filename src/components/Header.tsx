import styles from './Header.module.css'

interface HeaderProps {
  onCreateTask: () => void
}

export function Header({ onCreateTask }: HeaderProps) {
  return (
    <header className={styles.header}>
      <div className={styles.inner}>
        <h1 className={styles.logo}>TaskFlow</h1>
        <button className={styles.createBtn} onClick={onCreateTask}>
          <span className={styles.plus}>+</span>
          新建
        </button>
      </div>
    </header>
  )
}
